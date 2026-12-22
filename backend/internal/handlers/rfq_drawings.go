package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"factorymatch/internal/cloudinary"
	"factorymatch/internal/models"
)

// 2.2 Technical Drawing Upload and Version History.
//
//	POST /api/buyer/rfqs/{id}/drawings                      uploadRFQDrawing
//	GET  /api/rfqs/{id}/drawings                            listRFQDrawings
//	GET  /api/rfqs/{id}/drawings/{drawingId}/download-url   downloadRFQDrawingURL
//
// Upload validation and filename handling: rfq_drawings_upload.go.
// Storage: file_storage.go. Routes: handlers.go.

const (
	maxDrawingBytes           = 10 << 20
	maxDrawingMultipartBytes  = maxDrawingBytes + (1 << 20)
	maxDrawingNameRunes       = 120
	maxDrawingKeyRunes        = 80
	maxDrawingNoteRunes       = 1000
	maxDrawingFilenameRunes   = 255
	maxDrawingRevisionRetries = 5
	drawingDownloadTTL        = 15 * time.Minute
)

type rfqDrawingResponse struct {
	ID               uint      `json:"id"`
	RFQID            uint      `json:"rfq_id"`
	DrawingKey       string    `json:"drawing_key"`
	Name             string    `json:"name"`
	Revision         int       `json:"revision"`
	Note             string    `json:"note"`
	OriginalFilename string    `json:"original_filename"`
	ContentType      string    `json:"content_type"`
	SizeBytes        int64     `json:"size_bytes"`
	UploadedByID     uint      `json:"uploaded_by_id"`
	Format           string    `json:"format"`
	CreatedAt        time.Time `json:"created_at"`
}

func makeRFQDrawingResponse(drawing models.RFQDrawing) rfqDrawingResponse {
	return rfqDrawingResponse{
		ID:               drawing.ID,
		RFQID:            drawing.RFQID,
		DrawingKey:       drawing.DrawingKey,
		Name:             drawing.Name,
		Revision:         drawing.Revision,
		Note:             drawing.Note,
		OriginalFilename: drawing.OriginalFilename,
		ContentType:      drawing.ContentType,
		SizeBytes:        drawing.SizeBytes,
		UploadedByID:     drawing.UploadedByID,
		Format:           drawing.Format,
		CreatedAt:        drawing.CreatedAt,
	}
}

type drawingUploadInput struct {
	Name        string
	DrawingKey  string
	Note        string
	Filename    string
	Extension   string
	ContentType string
	Data        []byte
}

// uploadRFQDrawing stores a new revision of a named drawing. The same
// logical name advances that drawing's revision sequence; other names form
// independent drawing chains on the same RFQ.
func (h *Handler) uploadRFQDrawing(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	if h.storage == nil {
		writeError(w, http.StatusServiceUnavailable, "drawing storage is not configured")
		return
	}

	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if user.Role != models.RoleBuyer || user.Status != models.StatusActive {
		writeError(w, http.StatusForbidden, "active buyer account required")
		return
	}

	rfqID, ok := parseDrawingPathID(w, r, "id", "RFQ")
	if !ok {
		return
	}

	var rfq models.RFQ
	err := h.DB.WithContext(r.Context()).
		Where("id = ? AND buyer_id = ?", rfqID, user.ID).
		First(&rfq).Error
	if err != nil {
		writeDrawingLookupError(w, err, "RFQ not found")
		return
	}
	if !drawingUploadAllowed(rfq.Status) {
		writeError(w, http.StatusConflict, "drawings can only be uploaded to a draft or open RFQ")
		return
	}

	input, ok := readDrawingUpload(w, r)
	if !ok {
		return
	}

	for attempt := 0; attempt < maxDrawingRevisionRetries; attempt++ {
		revision, err := h.nextDrawingRevision(r.Context(), rfq.ID, input.DrawingKey)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not determine drawing revision")
			return
		}

		publicID, err := drawingPublicID(rfq.ID, input.DrawingKey, revision, input.Extension)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not prepare drawing upload")
			return
		}

		uploaded, err := h.storage.Upload(r.Context(), cloudinary.UploadRequest{
			PublicID:    publicID,
			Filename:    input.Filename,
			ContentType: input.ContentType,
			Data:        input.Data,
		})
		if err != nil {
			writeError(w, http.StatusBadGateway, "drawing storage upload failed")
			return
		}

		format := uploaded.Format
		if format == "" {
			format = input.Extension
		}
		drawing := models.RFQDrawing{
			RFQID:              rfq.ID,
			DrawingKey:         input.DrawingKey,
			Name:               input.Name,
			Revision:           revision,
			Note:               input.Note,
			OriginalFilename:   input.Filename,
			ContentType:        input.ContentType,
			SizeBytes:          int64(len(input.Data)),
			UploadedByID:       user.ID,
			CloudinaryPublicID: uploaded.PublicID,
			ResourceType:       uploaded.ResourceType,
			DeliveryType:       uploaded.DeliveryType,
			Format:             format,
		}

		err = h.createDrawingRevision(r.Context(), &drawing, user.ID)
		if err == nil {
			writeJSON(w, http.StatusCreated, makeRFQDrawingResponse(drawing))
			return
		}

		// The database is the source of truth for retained revisions. If it
		// rejects the row, remove the just-uploaded asset so it does not
		// become an untracked drawing.
		_ = h.storage.Destroy(r.Context(), uploaded.PublicID)

		if errors.Is(err, errDrawingRFQNotUploadable) {
			writeError(w, http.StatusConflict, "drawings can only be uploaded to a draft or open RFQ")
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "RFQ not found")
			return
		}
		if isDuplicateKeyError(err) {
			continue
		}
		writeError(w, http.StatusInternalServerError, "could not save drawing revision")
		return
	}

	writeError(w, http.StatusConflict, "could not allocate a drawing revision; retry the upload")
}

// listRFQDrawings returns every retained revision visible to the caller.
func (h *Handler) listRFQDrawings(w http.ResponseWriter, r *http.Request) {
	rfq, _, ok := h.authorizedDrawingRFQ(w, r)
	if !ok {
		return
	}

	drawings := make([]models.RFQDrawing, 0)
	err := h.DB.WithContext(r.Context()).
		Where("rfq_id = ?", rfq.ID).
		Order("drawing_key ASC, revision DESC, id DESC").
		Find(&drawings).Error
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not retrieve drawings")
		return
	}

	response := make([]rfqDrawingResponse, 0, len(drawings))
	for _, drawing := range drawings {
		response = append(response, makeRFQDrawingResponse(drawing))
	}
	writeJSON(w, http.StatusOK, response)
}

// downloadRFQDrawingURL authorizes the caller, then returns a short-lived
// Cloudinary private-download URL. Permanent asset URLs are never exposed.
func (h *Handler) downloadRFQDrawingURL(w http.ResponseWriter, r *http.Request) {
	if h.storage == nil {
		writeError(w, http.StatusServiceUnavailable, "drawing storage is not configured")
		return
	}

	rfq, _, ok := h.authorizedDrawingRFQ(w, r)
	if !ok {
		return
	}
	drawingID, ok := parseDrawingPathID(w, r, "drawingId", "drawing")
	if !ok {
		return
	}

	var drawing models.RFQDrawing
	err := h.DB.WithContext(r.Context()).
		Where("id = ? AND rfq_id = ?", drawingID, rfq.ID).
		First(&drawing).Error
	if err != nil {
		writeDrawingLookupError(w, err, "drawing not found")
		return
	}

	expiresAt := time.Now().Add(drawingDownloadTTL).UTC()
	downloadURL, err := h.storage.DownloadURL(
		drawing.CloudinaryPublicID,
		drawing.Format,
		expiresAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create drawing download URL")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"drawing_id":   drawing.ID,
		"download_url": downloadURL,
		"expires_at":   expiresAt.Format(time.RFC3339),
	})
}

func (h *Handler) authorizedDrawingRFQ(
	w http.ResponseWriter,
	r *http.Request,
) (models.RFQ, models.User, bool) {
	if !h.requireDB(w) {
		return models.RFQ{}, models.User{}, false
	}
	user, ok := currentUser(w, r)
	if !ok {
		return models.RFQ{}, models.User{}, false
	}
	if user.Status != models.StatusActive {
		writeError(w, http.StatusForbidden, "active account required")
		return models.RFQ{}, models.User{}, false
	}

	rfqID, ok := parseDrawingPathID(w, r, "id", "RFQ")
	if !ok {
		return models.RFQ{}, models.User{}, false
	}

	var rfq models.RFQ
	if err := h.DB.WithContext(r.Context()).First(&rfq, rfqID).Error; err != nil {
		writeDrawingLookupError(w, err, "RFQ not found")
		return models.RFQ{}, models.User{}, false
	}

	allowed, err := h.canAccessRFQDrawings(r.Context(), user, rfq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not verify drawing access")
		return models.RFQ{}, models.User{}, false
	}
	if !allowed {
		writeError(w, http.StatusForbidden, "you do not have access to this RFQ's drawings")
		return models.RFQ{}, models.User{}, false
	}
	return rfq, user, true
}

func (h *Handler) canAccessRFQDrawings(
	ctx context.Context,
	user models.User,
	rfq models.RFQ,
) (bool, error) {
	if user.Status != models.StatusActive {
		return false, nil
	}

	switch user.Role {
	case models.RoleAdmin:
		return true, nil
	case models.RoleBuyer:
		return rfq.BuyerID == user.ID, nil
	case models.RoleManufacturer:
		var count int64
		err := h.DB.WithContext(ctx).
			Model(&models.RFQInvitation{}).
			Joins("JOIN workshops ON workshops.id = rfq_invitations.workshop_id").
			Where("rfq_invitations.rfq_id = ?", rfq.ID).
			Where("workshops.user_id = ?", user.ID).
			Where("rfq_invitations.status IN ?", []models.InvitationStatus{
				models.InvitePending,
				models.InviteAccepted,
			}).
			Count(&count).Error
		return count > 0, err
	default:
		return false, nil
	}
}

func (h *Handler) nextDrawingRevision(
	ctx context.Context,
	rfqID uint,
	drawingKey string,
) (int, error) {
	var latest models.RFQDrawing
	err := h.DB.WithContext(ctx).
		Select("revision").
		Where("rfq_id = ? AND drawing_key = ?", rfqID, drawingKey).
		Order("revision DESC").
		First(&latest).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	return latest.Revision + 1, nil
}

var errDrawingRFQNotUploadable = errors.New("RFQ is not uploadable")

func (h *Handler) createDrawingRevision(
	ctx context.Context,
	drawing *models.RFQDrawing,
	buyerID uint,
) error {
	return h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rfq models.RFQ
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND buyer_id = ?", drawing.RFQID, buyerID).
			First(&rfq).Error
		if err != nil {
			return err
		}
		if !drawingUploadAllowed(rfq.Status) {
			return errDrawingRFQNotUploadable
		}
		return tx.Create(drawing).Error
	})
}

func drawingUploadAllowed(status models.RFQStatus) bool {
	return status == models.RFQDraft || status == models.RFQOpen
}
