package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"factorymatch/internal/cloudinary"
	"factorymatch/internal/models"
	"factorymatch/internal/services"

	"gorm.io/gorm"
)

// 4.1 Sample Approval.
//
//	GET   /api/orders/{id}/samples                                       getLatestOrderSample
//	GET   /api/orders/{id}/samples/history                               listOrderSamples
//	POST  /api/orders/{id}/samples                                       submitOrderSample
//	PATCH /api/orders/{id}/samples/{sampleId}                            reviewOrderSample
//	GET   /api/orders/{id}/samples/{sampleId}/photos/{photoId}/download-url  downloadSamplePhotoURL
//
// requireApprovedSample (below) is the gate updateMilestone calls before a
// milestone status change. Storage: file_storage.go. Routes: handlers.go.

const (
	maxSamplePhotos        = 5
	maxSamplePhotoBytes    = 10 << 20
	samplePhotoDownloadTTL = 15 * time.Minute
)

var errSampleChanged = errors.New("only the latest submitted sample can be reviewed")
var errSampleLive = errors.New("a sample is already pending or approved for this order")

type samplePhotoResponse struct {
	ID               uint      `json:"id"`
	SampleID         uint      `json:"sample_id"`
	OriginalFilename string    `json:"original_filename"`
	ContentType      string    `json:"content_type"`
	SizeBytes        int64     `json:"size_bytes"`
	Format           string    `json:"format"`
	CreatedAt        time.Time `json:"created_at"`
}

type sampleResponse struct {
	models.Sample
	Photos []samplePhotoResponse `json:"photos"`
}

func makeSampleResponse(sample models.Sample, photos []models.SamplePhoto) sampleResponse {
	rows := make([]samplePhotoResponse, 0, len(photos))
	for _, photo := range photos {
		rows = append(rows, samplePhotoResponse{
			ID: photo.ID, SampleID: photo.SampleID, OriginalFilename: photo.OriginalFilename,
			ContentType: photo.ContentType, SizeBytes: photo.SizeBytes,
			Format: photo.Format, CreatedAt: photo.CreatedAt,
		})
	}
	return sampleResponse{Sample: sample, Photos: rows}
}

func samplePhotos(tx *gorm.DB, sampleID uint) ([]models.SamplePhoto, error) {
	photos := make([]models.SamplePhoto, 0)
	err := tx.Where("sample_id = ?", sampleID).Order("id ASC").Find(&photos).Error
	return photos, err
}

func latestOrderSample(tx *gorm.DB, orderID uint) (models.Sample, error) {
	var sample models.Sample
	err := tx.Where("order_id = ?", orderID).Order("created_at DESC, id DESC").First(&sample).Error
	return sample, err
}

func (h *Handler) authorizedSampleOrder(w http.ResponseWriter, r *http.Request) (models.User, uint, bool) {
	if !h.requireDB(w) {
		return models.User{}, 0, false
	}
	user, ok := productionUser(w, r)
	if !ok {
		return user, 0, false
	}
	id, ok := productionID(w, r, "id")
	if !ok {
		return user, 0, false
	}
	var order models.ManufacturingOrder
	if err := productionOrderScope(h.DB.WithContext(r.Context()), user).First(&order, id).Error; err != nil {
		writeSampleError(w, err)
		return user, 0, false
	}
	return user, id, true
}

func (h *Handler) getLatestOrderSample(w http.ResponseWriter, r *http.Request) {
	_, id, ok := h.authorizedSampleOrder(w, r)
	if !ok {
		return
	}
	tx := h.DB.WithContext(r.Context())
	sample, err := latestOrderSample(tx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		writeSampleError(w, err)
		return
	}
	photos, err := samplePhotos(tx, sample.ID)
	if err != nil {
		writeSampleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, makeSampleResponse(sample, photos))
}

func (h *Handler) listOrderSamples(w http.ResponseWriter, r *http.Request) {
	_, id, ok := h.authorizedSampleOrder(w, r)
	if !ok {
		return
	}
	tx := h.DB.WithContext(r.Context())
	samples := make([]models.Sample, 0)
	if err := tx.Where("order_id = ?", id).Order("created_at DESC, id DESC").Find(&samples).Error; err != nil {
		writeSampleError(w, err)
		return
	}
	response := make([]sampleResponse, 0, len(samples))
	for _, sample := range samples {
		photos, err := samplePhotos(tx, sample.ID)
		if err != nil {
			writeSampleError(w, err)
			return
		}
		response = append(response, makeSampleResponse(sample, photos))
	}
	writeJSON(w, http.StatusOK, response)
}

type samplePhotoUpload struct {
	Filename    string
	ContentType string
	Format      string
	Data        []byte
}

func readSampleSubmission(w http.ResponseWriter, r *http.Request) (string, string, []samplePhotoUpload, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxSamplePhotos*maxSamplePhotoBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "submit sample measurements, notes, and photos as multipart form data")
		return "", "", nil, false
	}
	measurements := strings.TrimSpace(r.FormValue("measurements"))
	notes := strings.TrimSpace(r.FormValue("notes"))
	if measurements == "" || utf8.RuneCountInString(measurements) > 2000 || utf8.RuneCountInString(notes) > 2000 {
		writeError(w, http.StatusBadRequest, "enter sample measurements and optional notes of up to 2000 characters each")
		return "", "", nil, false
	}
	files := r.MultipartForm.File["photos"]
	if len(files) == 0 || len(files) > maxSamplePhotos {
		writeError(w, http.StatusBadRequest, "attach between 1 and 5 sample photos")
		return "", "", nil, false
	}
	uploads := make([]samplePhotoUpload, 0, len(files))
	for _, header := range files {
		if header.Size <= 0 || header.Size > maxSamplePhotoBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "each sample photo must be 10 MB or smaller")
			return "", "", nil, false
		}
		file, err := header.Open()
		if err != nil {
			writeError(w, http.StatusBadRequest, "could not read sample photo")
			return "", "", nil, false
		}
		data, err := io.ReadAll(io.LimitReader(file, maxSamplePhotoBytes+1))
		_ = file.Close()
		if err != nil || len(data) == 0 || len(data) > maxSamplePhotoBytes {
			writeError(w, http.StatusBadRequest, "could not read sample photo")
			return "", "", nil, false
		}
		contentType := http.DetectContentType(data)
		format := map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}[contentType]
		if format == "" {
			writeError(w, http.StatusBadRequest, "sample photos must be JPEG, PNG, or WebP images")
			return "", "", nil, false
		}
		filename := filepath.Base(strings.TrimSpace(header.Filename))
		if filename == "." || filename == "" || utf8.RuneCountInString(filename) > 255 {
			filename = "sample-photo." + format
		}
		uploads = append(uploads, samplePhotoUpload{Filename: filename, ContentType: contentType, Format: format, Data: data})
	}
	return measurements, notes, uploads, true
}

func samplePhotoPublicID(orderID uint, format string) (string, error) {
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("factorymatch/orders/%d/samples/%s.%s", orderID, hex.EncodeToString(suffix[:]), format), nil
}

func (h *Handler) submitOrderSample(w http.ResponseWriter, r *http.Request) {
	user, id, ok := h.authorizedSampleOrder(w, r)
	if !ok {
		return
	}
	if h.storage == nil {
		writeError(w, http.StatusServiceUnavailable, "sample photo storage is not configured")
		return
	}
	measurements, notes, uploads, ok := readSampleSubmission(w, r)
	if !ok {
		return
	}
	uploaded := make([]models.SamplePhoto, 0, len(uploads))
	rollback := func() {
		for _, photo := range uploaded {
			_ = h.storage.Destroy(r.Context(), photo.CloudinaryPublicID)
		}
	}
	for _, upload := range uploads {
		publicID, err := samplePhotoPublicID(id, upload.Format)
		if err != nil {
			rollback()
			writeError(w, http.StatusInternalServerError, "could not prepare sample photo upload")
			return
		}
		result, err := h.storage.Upload(r.Context(), cloudinary.UploadRequest{
			PublicID: publicID, Filename: upload.Filename, ContentType: upload.ContentType, Data: upload.Data,
		})
		if err != nil {
			rollback()
			writeError(w, http.StatusBadGateway, "sample photo storage upload failed")
			return
		}
		format := result.Format
		if format == "" {
			format = upload.Format
		}
		uploaded = append(uploaded, models.SamplePhoto{
			OriginalFilename: upload.Filename, ContentType: upload.ContentType,
			SizeBytes: int64(len(upload.Data)), UploadedByID: user.ID,
			CloudinaryPublicID: result.PublicID, ResourceType: result.ResourceType,
			DeliveryType: result.DeliveryType, Format: format,
		})
	}
	sample := models.Sample{OrderID: id, Measurements: measurements, Notes: notes, Status: "submitted"}
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if _, err := lockProductionOrder(tx, user, id); err != nil {
			return err
		}
		latest, err := latestOrderSample(tx, id)
		if err == nil && latest.Status != "rejected" {
			return errSampleLive
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Create(&sample).Error; err != nil {
			return err
		}
		for i := range uploaded {
			uploaded[i].SampleID = sample.ID
		}
		return tx.Create(&uploaded).Error
	})
	if err != nil {
		rollback()
		writeSampleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, makeSampleResponse(sample, uploaded))
}

func (h *Handler) downloadSamplePhotoURL(w http.ResponseWriter, r *http.Request) {
	if h.storage == nil {
		writeError(w, http.StatusServiceUnavailable, "sample photo storage is not configured")
		return
	}
	_, orderID, ok := h.authorizedSampleOrder(w, r)
	if !ok {
		return
	}
	sampleID, ok := productionID(w, r, "sampleId")
	if !ok {
		return
	}
	photoID, ok := productionID(w, r, "photoId")
	if !ok {
		return
	}
	var photo models.SamplePhoto
	err := h.DB.WithContext(r.Context()).
		Joins("JOIN samples ON samples.id = sample_photos.sample_id").
		Where("sample_photos.id = ? AND sample_photos.sample_id = ? AND samples.order_id = ?", photoID, sampleID, orderID).
		First(&photo).Error
	if err != nil {
		writeSampleError(w, err)
		return
	}
	expiresAt := time.Now().Add(samplePhotoDownloadTTL).UTC()
	downloadURL, err := h.storage.ViewURL(photo.CloudinaryPublicID, photo.Format, expiresAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create sample photo download URL")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"photo_id": photo.ID, "download_url": downloadURL, "expires_at": expiresAt.Format(time.RFC3339),
	})
}

func (h *Handler) reviewOrderSample(w http.ResponseWriter, r *http.Request) {
	user, id, ok := h.authorizedSampleOrder(w, r)
	if !ok {
		return
	}
	sampleID, ok := productionID(w, r, "sampleId")
	if !ok {
		return
	}
	var input struct {
		Status  string `json:"status"`
		Comment string `json:"review_comment"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	input.Comment = strings.TrimSpace(input.Comment)
	if (input.Status != "approved" && input.Status != "rejected") || utf8.RuneCountInString(input.Comment) > 2000 {
		writeError(w, http.StatusBadRequest, "choose approved or rejected with a review comment up to 2000 characters")
		return
	}
	if input.Status == "rejected" && input.Comment == "" {
		writeError(w, http.StatusBadRequest, "explain why the sample is being rejected")
		return
	}
	var sample models.Sample
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if _, err := lockProductionOrder(tx, user, id); err != nil {
			return err
		}
		latest, err := latestOrderSample(tx, id)
		if err != nil {
			return err
		}
		if latest.ID != sampleID || latest.Status != "submitted" {
			return errSampleChanged
		}
		sample = latest
		if err := tx.Model(&sample).Updates(map[string]any{"status": input.Status, "review_comment": input.Comment}).Error; err != nil {
			return err
		}
		sample.Status = input.Status
		sample.ReviewComment = input.Comment
		return nil
	})
	if err != nil {
		writeSampleError(w, err)
		return
	}
	photos, err := samplePhotos(h.DB.WithContext(r.Context()), sample.ID)
	if err != nil {
		writeSampleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, makeSampleResponse(sample, photos))
}

func writeSampleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, http.StatusNotFound, "order or sample not found")
	case errors.Is(err, services.ErrProductionOrder), errors.Is(err, errSampleChanged), errors.Is(err, errSampleLive):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "could not manage sample")
	}
}

// requireApprovedSample is the 4.1 gate on milestone transitions: when the
// buyer required a sample at award, or the milestone itself requires sample
// approval, the latest sample must be approved before status can change.
// Called from updateMilestone (production_milestones.go) inside its
// transaction.
func requireApprovedSample(tx *gorm.DB, order models.ManufacturingOrder, milestone models.Milestone) error {
	if !order.SampleRequired && !milestone.RequiresSampleApproval {
		return nil
	}
	sample, err := latestOrderSample(tx, order.ID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return services.ErrMilestoneSample
	}
	if err != nil {
		return err
	}
	if sample.Status != "approved" {
		return services.ErrMilestoneSample
	}
	return nil
}
