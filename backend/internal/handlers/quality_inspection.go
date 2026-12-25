package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"factorymatch/internal/cloudinary"
	"factorymatch/internal/models"
	"factorymatch/internal/services"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxInspectionPhotos         = 5
	maxInspectionPhotoBytes     = 10 << 20
	inspectionPhotoViewTTL      = 15 * time.Minute
	maxQualityIssueCommentRunes = 2000
)

type inspectionPhotoUpload struct {
	Filename    string
	ContentType string
	Format      string
	Data        []byte
}

type inspectionPhotoResponse struct {
	ID               uint      `json:"id"`
	InspectionID     uint      `json:"inspection_id"`
	OriginalFilename string    `json:"original_filename"`
	ContentType      string    `json:"content_type"`
	SizeBytes        int64     `json:"size_bytes"`
	Format           string    `json:"format"`
	CreatedAt        time.Time `json:"created_at"`
}

type qualityIssueResponse struct {
	models.QualityIssue
	Events []models.QualityIssueEvent `json:"events"`
}

type inspectionResponse struct {
	models.Inspection
	Photos []inspectionPhotoResponse `json:"photos"`
	Issues []qualityIssueResponse    `json:"issues"`
}

func inspectionPhotoView(photo models.InspectionPhoto) inspectionPhotoResponse {
	return inspectionPhotoResponse{
		ID: photo.ID, InspectionID: photo.InspectionID,
		OriginalFilename: photo.OriginalFilename, ContentType: photo.ContentType,
		SizeBytes: photo.SizeBytes, Format: photo.Format, CreatedAt: photo.CreatedAt,
	}
}

func (h *Handler) authorizedInspectionOrder(w http.ResponseWriter, r *http.Request) (models.User, models.ManufacturingOrder, bool) {
	if !h.requireDB(w) {
		return models.User{}, models.ManufacturingOrder{}, false
	}
	user, ok := productionUser(w, r)
	if !ok {
		return user, models.ManufacturingOrder{}, false
	}
	id, ok := productionID(w, r, "id")
	if !ok {
		return user, models.ManufacturingOrder{}, false
	}
	var order models.ManufacturingOrder
	if err := productionOrderScope(h.DB.WithContext(r.Context()), user).
		Where("manufacturing_orders.id = ?", id).First(&order).Error; err != nil {
		writeInspectionError(w, err)
		return user, order, false
	}
	return user, order, true
}

func lockInspectionOrder(tx *gorm.DB, user models.User, orderID uint) (models.ManufacturingOrder, error) {
	var order models.ManufacturingOrder
	err := productionOrderScope(tx, user).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("manufacturing_orders.id = ?", orderID).First(&order).Error
	return order, err
}

func loadInspectionResponse(tx *gorm.DB, orderID, inspectionID uint) (inspectionResponse, error) {
	var inspection models.Inspection
	if err := tx.Where("id = ? AND order_id = ?", inspectionID, orderID).First(&inspection).Error; err != nil {
		return inspectionResponse{}, err
	}
	response := inspectionResponse{
		Inspection: inspection,
		Photos:     make([]inspectionPhotoResponse, 0),
		Issues:     make([]qualityIssueResponse, 0),
	}
	photos := make([]models.InspectionPhoto, 0)
	if err := tx.Where("inspection_id = ?", inspection.ID).Order("id ASC").Find(&photos).Error; err != nil {
		return inspectionResponse{}, err
	}
	for _, photo := range photos {
		response.Photos = append(response.Photos, inspectionPhotoView(photo))
	}
	issues := make([]models.QualityIssue, 0)
	if err := tx.Where("inspection_id = ?", inspection.ID).Order("id ASC").Find(&issues).Error; err != nil {
		return inspectionResponse{}, err
	}
	for _, issue := range issues {
		events := make([]models.QualityIssueEvent, 0)
		if err := tx.Where("quality_issue_id = ?", issue.ID).Order("id ASC").Find(&events).Error; err != nil {
			return inspectionResponse{}, err
		}
		response.Issues = append(response.Issues, qualityIssueResponse{QualityIssue: issue, Events: events})
	}
	return response, nil
}

func (h *Handler) listOrderInspections(w http.ResponseWriter, r *http.Request) {
	_, order, ok := h.authorizedInspectionOrder(w, r)
	if !ok {
		return
	}
	tx := h.DB.WithContext(r.Context())
	inspections := make([]models.Inspection, 0)
	if err := tx.Where("order_id = ?", order.ID).Order("created_at DESC, id DESC").Find(&inspections).Error; err != nil {
		writeInspectionError(w, err)
		return
	}
	response := make([]inspectionResponse, 0, len(inspections))
	for _, inspection := range inspections {
		item, err := loadInspectionResponse(tx, order.ID, inspection.ID)
		if err != nil {
			writeInspectionError(w, err)
			return
		}
		response = append(response, item)
	}
	writeJSON(w, http.StatusOK, response)
}

func readInspectionSubmission(w http.ResponseWriter, r *http.Request) (string, string, string, []inspectionPhotoUpload, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxInspectionPhotos*maxInspectionPhotoBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "inspection submission is too large")
		} else {
			writeError(w, http.StatusBadRequest, "submit checklist, measured results, issue notes, and photos as multipart form data")
		}
		return "", "", "", nil, false
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	checklist := strings.TrimSpace(r.FormValue("checklist"))
	results := strings.TrimSpace(r.FormValue("results"))
	issueNotes := strings.TrimSpace(r.FormValue("issue_notes"))
	if err := services.ValidateInspectionContent(checklist, results, issueNotes); err != nil {
		writeInspectionError(w, err)
		return "", "", "", nil, false
	}
	files := r.MultipartForm.File["photos"]
	if len(files) > maxInspectionPhotos {
		writeError(w, http.StatusBadRequest, "attach no more than 5 inspection photos")
		return "", "", "", nil, false
	}
	uploads := make([]inspectionPhotoUpload, 0, len(files))
	for _, header := range files {
		if header.Size <= 0 || header.Size > maxInspectionPhotoBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "each inspection photo must be 10 MB or smaller")
			return "", "", "", nil, false
		}
		file, err := header.Open()
		if err != nil {
			writeError(w, http.StatusBadRequest, "could not read inspection photo")
			return "", "", "", nil, false
		}
		data, readErr := io.ReadAll(io.LimitReader(file, maxInspectionPhotoBytes+1))
		closeErr := file.Close()
		if readErr != nil || closeErr != nil || len(data) == 0 || len(data) > maxInspectionPhotoBytes {
			writeError(w, http.StatusBadRequest, "could not read inspection photo")
			return "", "", "", nil, false
		}
		contentType := http.DetectContentType(data)
		format := map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}[contentType]
		if format == "" {
			writeError(w, http.StatusBadRequest, "inspection photos must be JPEG, PNG, or WebP images")
			return "", "", "", nil, false
		}
		filename := strings.ReplaceAll(strings.TrimSpace(header.Filename), "\\", "/")
		filename = filepath.Base(filename)
		if filename == "." || filename == "" || utf8.RuneCountInString(filename) > 255 {
			filename = "inspection-photo." + format
		}
		extension := strings.ToLower(filepath.Ext(filename))
		if (format == "jpg" && extension != ".jpg" && extension != ".jpeg") ||
			(format != "jpg" && extension != "."+format) {
			writeError(w, http.StatusBadRequest, "inspection photo filename extension must match its image content")
			return "", "", "", nil, false
		}
		uploads = append(uploads, inspectionPhotoUpload{
			Filename: filename, ContentType: contentType, Format: format, Data: data,
		})
	}
	return checklist, results, issueNotes, uploads, true
}

func inspectionPhotoPublicID(orderID uint, format string) (string, error) {
	var suffix [16]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("factorymatch/orders/%d/inspections/%s.%s", orderID, hex.EncodeToString(suffix[:]), format), nil
}

func cleanupInspectionUploads(storage fileStorage, ctx context.Context, photos []models.InspectionPhoto) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	for _, photo := range photos {
		if err := storage.Destroy(cleanupCtx, photo.CloudinaryPublicID); err != nil {
			slog.Error("inspection photo cleanup failed", "error", err)
		}
	}
}

func (h *Handler) createOrderInspection(w http.ResponseWriter, r *http.Request) {
	user, order, ok := h.authorizedInspectionOrder(w, r)
	if !ok {
		return
	}
	checklist, results, issueNotes, uploads, ok := readInspectionSubmission(w, r)
	if !ok {
		return
	}
	if len(uploads) > 0 && h.storage == nil {
		writeError(w, http.StatusServiceUnavailable, "inspection photo storage is not configured")
		return
	}

	uploaded := make([]models.InspectionPhoto, 0, len(uploads))
	for _, upload := range uploads {
		publicID, err := inspectionPhotoPublicID(order.ID, upload.Format)
		if err != nil {
			cleanupInspectionUploads(h.storage, r.Context(), uploaded)
			writeError(w, http.StatusInternalServerError, "could not prepare inspection photo upload")
			return
		}
		result, err := h.storage.Upload(r.Context(), cloudinary.UploadRequest{
			PublicID: publicID, Filename: upload.Filename, ContentType: upload.ContentType, Data: upload.Data,
		})
		if err != nil {
			cleanupInspectionUploads(h.storage, r.Context(), uploaded)
			writeError(w, http.StatusBadGateway, "inspection photo storage upload failed")
			return
		}
		format := result.Format
		if format == "" {
			format = upload.Format
		}
		uploaded = append(uploaded, models.InspectionPhoto{
			OriginalFilename: upload.Filename, ContentType: upload.ContentType,
			SizeBytes: int64(len(upload.Data)), UploadedByID: user.ID,
			CloudinaryPublicID: result.PublicID, ResourceType: result.ResourceType,
			DeliveryType: result.DeliveryType, Format: format,
		})
	}

	creatorID := user.ID
	inspection := models.Inspection{
		OrderID: order.ID, CreatedByID: &creatorID,
		Checklist: checklist, Results: results, IssueNotes: issueNotes,
	}
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if _, err := lockInspectionOrder(tx, user, order.ID); err != nil {
			return err
		}
		if err := tx.Create(&inspection).Error; err != nil {
			return err
		}
		for i := range uploaded {
			uploaded[i].InspectionID = inspection.ID
		}
		if len(uploaded) > 0 {
			if err := tx.Create(&uploaded).Error; err != nil {
				return err
			}
		}
		if issueNotes != "" {
			issue := models.QualityIssue{
				InspectionID: inspection.ID, Description: issueNotes,
				Status: services.QualityIssueOpen, OpenedByID: user.ID,
			}
			if err := tx.Create(&issue).Error; err != nil {
				return err
			}
			event := models.QualityIssueEvent{
				QualityIssueID: issue.ID, ActorID: user.ID,
				Action: "opened", ToStatus: services.QualityIssueOpen,
			}
			if err := tx.Create(&event).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		cleanupInspectionUploads(h.storage, r.Context(), uploaded)
		writeInspectionError(w, err)
		return
	}
	response, err := loadInspectionResponse(h.DB.WithContext(r.Context()), order.ID, inspection.ID)
	if err != nil {
		writeInspectionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, response)
}

func (h *Handler) inspectionPhotoViewURL(w http.ResponseWriter, r *http.Request) {
	if h.storage == nil {
		writeError(w, http.StatusServiceUnavailable, "inspection photo storage is not configured")
		return
	}
	_, order, ok := h.authorizedInspectionOrder(w, r)
	if !ok {
		return
	}
	inspectionID, ok := productionID(w, r, "inspectionId")
	if !ok {
		return
	}
	photoID, ok := productionID(w, r, "photoId")
	if !ok {
		return
	}
	var photo models.InspectionPhoto
	err := h.DB.WithContext(r.Context()).
		Joins("JOIN inspections ON inspections.id = inspection_photos.inspection_id").
		Where("inspection_photos.id = ? AND inspection_photos.inspection_id = ? AND inspections.order_id = ?", photoID, inspectionID, order.ID).
		First(&photo).Error
	if err != nil {
		writeInspectionError(w, err)
		return
	}
	expiresAt := time.Now().Add(inspectionPhotoViewTTL).UTC()
	viewURL, err := h.storage.ViewURL(photo.CloudinaryPublicID, photo.Format, expiresAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create inspection photo view URL")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"photo_id": photo.ID, "view_url": viewURL, "expires_at": expiresAt.Format(time.RFC3339),
	})
}

type qualityIssueActionInput struct {
	Comment    string `json:"comment"`
	Resolution string `json:"resolution"`
}

func readQualityIssueAction(w http.ResponseWriter, r *http.Request, status string, input *qualityIssueActionInput) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	decode := func(value any) bool {
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(value); err != nil {
			writeError(w, http.StatusBadRequest, "invalid quality issue JSON")
			return false
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			writeError(w, http.StatusBadRequest, "invalid quality issue JSON")
			return false
		}
		return true
	}
	switch status {
	case services.QualityIssueUnderReview, services.QualityIssueClosed:
		var body struct {
			Comment string `json:"comment"`
		}
		if !decode(&body) {
			return false
		}
		input.Comment = body.Comment
	case services.QualityIssueResolved:
		var body struct {
			Resolution string `json:"resolution"`
		}
		if !decode(&body) {
			return false
		}
		input.Resolution = body.Resolution
	default:
		writeError(w, http.StatusBadRequest, "invalid quality issue action")
		return false
	}
	input.Comment = strings.TrimSpace(input.Comment)
	input.Resolution = strings.TrimSpace(input.Resolution)
	if utf8.RuneCountInString(input.Comment) > maxQualityIssueCommentRunes ||
		utf8.RuneCountInString(input.Resolution) > maxQualityIssueCommentRunes {
		writeError(w, http.StatusBadRequest, "quality issue comments and resolutions must be 2000 characters or fewer")
		return false
	}
	return true
}

func (h *Handler) flagQualityIssue(w http.ResponseWriter, r *http.Request) {
	h.updateQualityIssue(w, r, services.QualityIssueUnderReview)
}

func (h *Handler) resolveQualityIssue(w http.ResponseWriter, r *http.Request) {
	h.updateQualityIssue(w, r, services.QualityIssueResolved)
}

func (h *Handler) closeQualityIssue(w http.ResponseWriter, r *http.Request) {
	h.updateQualityIssue(w, r, services.QualityIssueClosed)
}

func (h *Handler) updateQualityIssue(w http.ResponseWriter, r *http.Request, toStatus string) {
	user, order, ok := h.authorizedInspectionOrder(w, r)
	if !ok {
		return
	}
	inspectionID, ok := productionID(w, r, "inspectionId")
	if !ok {
		return
	}
	issueID, ok := productionID(w, r, "issueId")
	if !ok {
		return
	}
	var input qualityIssueActionInput
	if !readQualityIssueAction(w, r, toStatus, &input) {
		return
	}
	switch toStatus {
	case services.QualityIssueUnderReview:
		if user.Role != models.RoleBuyer {
			writeError(w, http.StatusForbidden, "only the order buyer can flag a quality issue")
			return
		}
		if input.Comment == "" {
			writeError(w, http.StatusBadRequest, "add a comment when flagging a quality issue")
			return
		}
	case services.QualityIssueResolved:
		if user.Role != models.RoleManufacturer {
			writeError(w, http.StatusForbidden, "only the assigned manufacturer can resolve a quality issue")
			return
		}
		if input.Resolution == "" {
			writeError(w, http.StatusBadRequest, "document the resolution before resolving a quality issue")
			return
		}
	case services.QualityIssueClosed:
		if user.Role != models.RoleBuyer {
			writeError(w, http.StatusForbidden, "only the order buyer can close a quality issue")
			return
		}
	}

	var issue models.QualityIssue
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if _, err := lockInspectionOrder(tx, user, order.ID); err != nil {
			return err
		}
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Joins("JOIN inspections ON inspections.id = quality_issues.inspection_id").
			Where("quality_issues.id = ? AND quality_issues.inspection_id = ? AND inspections.order_id = ?", issueID, inspectionID, order.ID).
			First(&issue).Error
		if err != nil {
			return err
		}
		fromStatus := issue.Status
		if err := services.ValidateQualityIssueTransition(issue.Status, toStatus); err != nil {
			return err
		}
		updates := map[string]any{"status": toStatus}
		action := toStatus
		comment := input.Comment
		if toStatus == services.QualityIssueUnderReview {
			action = "flagged"
		}
		if toStatus == services.QualityIssueResolved {
			updates["resolution"] = input.Resolution
			comment = input.Resolution
		}
		if err := tx.Model(&issue).Updates(updates).Error; err != nil {
			return err
		}
		event := models.QualityIssueEvent{
			QualityIssueID: issue.ID, ActorID: user.ID, Action: action,
			FromStatus: fromStatus, ToStatus: toStatus, Comment: comment,
		}
		return tx.Create(&event).Error
	})
	if err != nil {
		writeInspectionError(w, err)
		return
	}
	response, err := loadInspectionResponse(h.DB.WithContext(r.Context()), order.ID, inspectionID)
	if err != nil {
		writeInspectionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func writeInspectionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, http.StatusNotFound, "order, inspection, issue, or photo not found")
	case errors.Is(err, services.ErrInspectionInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrQualityIssueTransition):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "could not manage quality inspection")
	}
}
