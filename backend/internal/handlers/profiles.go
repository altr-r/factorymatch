package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"factorymatch/internal/cloudinary"
	"factorymatch/internal/models"
)

type workshopRequest struct {
	Name               string `json:"name"`
	Address            string `json:"address"`
	ContactDetails     string `json:"contact_details"`
	OperatingLocations string `json:"operating_locations"`
	Description        string `json:"description"`
}

// loadWorkshop loads the workshop named by the {id} path value.
// Bad id → 400, missing workshop → 404.
func (h *Handler) loadWorkshop(w http.ResponseWriter, r *http.Request) (models.Workshop, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid workshop id")
		return models.Workshop{}, false
	}
	var ws models.Workshop
	if err := h.DB.First(&ws, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "workshop not found")
		} else {
			writeError(w, http.StatusInternalServerError, "could not load workshop")
		}
		return models.Workshop{}, false
	}
	return ws, true
}

// createWorkshop creates the signed-in manufacturer's workshop.
// Manufacturer role only (enforced on the route). Name and address are
// required. New workshops start unverified, verification pending —
// verification itself is C.2's job, not this endpoint's.
func (h *Handler) createWorkshop(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req workshopRequest
	if !readJSON(w, r, &req) {
		return
	}
	if req.Name == "" || req.Address == "" {
		writeError(w, http.StatusBadRequest, "name and address are required")
		return
	}
	ws := models.Workshop{
		UserID:             user.ID,
		Name:               req.Name,
		Address:            req.Address,
		ContactDetails:     req.ContactDetails,
		OperatingLocations: req.OperatingLocations,
		Description:        req.Description,
		VerificationStatus: "pending",
	}
	if err := h.DB.Create(&ws).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not create workshop")
		return
	}
	writeJSON(w, http.StatusCreated, ws)
}

// getMyWorkshop returns the signed-in manufacturer's own workshop
// (the earliest one they created). 404 when they have not created one yet.
func (h *Handler) getMyWorkshop(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var ws models.Workshop
	if err := h.DB.Where("user_id = ?", user.ID).Order("id").First(&ws).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "no workshop yet")
			return
		}
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, ws)
}

// getWorkshop returns the full profile to its owner or an admin; anyone
// else gets the public view, and only when the workshop is verified.
func (h *Handler) getWorkshop(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	if ws.UserID == user.ID || user.Role == models.RoleAdmin {
		writeJSON(w, http.StatusOK, ws)
		return
	}
	if !h.workshopIsPublic(ws) {
		writeError(w, http.StatusNotFound, "workshop not found")
		return
	}
	h.writePublicWorkshop(w, ws)
}

// updateWorkshop edits a workshop. Owner only: anyone else gets 403.
// Only the five profile fields change — Verified, VerificationStatus and
// UserID are never touched here.
func (h *Handler) updateWorkshop(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	if ws.UserID != user.ID {
		writeError(w, http.StatusForbidden, "not your workshop")
		return
	}
	var req workshopRequest
	if !readJSON(w, r, &req) {
		return
	}
	ws.Name = req.Name
	ws.Address = req.Address
	ws.ContactDetails = req.ContactDetails
	ws.OperatingLocations = req.OperatingLocations
	ws.Description = req.Description
	if err := h.DB.Save(&ws).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update workshop")
		return
	}
	writeJSON(w, http.StatusOK, ws)
}

type publicWorkshopResponse struct {
	ID                 uint                    `json:"id"`
	Name               string                  `json:"name"`
	Address            string                  `json:"address"`
	ContactDetails     string                  `json:"contact_details"`
	OperatingLocations string                  `json:"operating_locations"`
	Description        string                  `json:"description"`
	Verified           bool                    `json:"verified"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`
	Photos             []workshopPhotoResponse `json:"photos,omitempty"`
	Capabilities       []models.Capability     `json:"capabilities,omitempty"`
}

func toPublicWorkshop(ws models.Workshop) publicWorkshopResponse {
	return publicWorkshopResponse{
		ID:                 ws.ID,
		Name:               ws.Name,
		Address:            ws.Address,
		ContactDetails:     ws.ContactDetails,
		OperatingLocations: ws.OperatingLocations,
		Description:        ws.Description,
		Verified:           ws.Verified,
		CreatedAt:          ws.CreatedAt,
		UpdatedAt:          ws.UpdatedAt,
	}
}

func (h *Handler) workshopIsPublic(ws models.Workshop) bool {
	if !ws.Verified || ws.VerificationStatus != "approved" {
		return false
	}
	var owner models.User
	if err := h.DB.First(&owner, ws.UserID).Error; err != nil {
		return false
	}
	return owner.Role == models.RoleManufacturer && owner.Status == models.StatusActive
}

// getPublicWorkshop is the buyer-facing view: public details of a verified
// workshop only (404 otherwise). Verification documents are never part of
// this model, so they can never leak through this endpoint.
func (h *Handler) getPublicWorkshop(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	if !h.workshopIsPublic(ws) {
		writeError(w, http.StatusNotFound, "workshop not found")
		return
	}
	h.writePublicWorkshop(w, ws)
}

func (h *Handler) writePublicWorkshop(w http.ResponseWriter, ws models.Workshop) {
	photos, _ := h.workshopPhotos(ws.ID)
	caps := []models.Capability{}
	_ = h.DB.Where("workshop_id = ?", ws.ID).Find(&caps).Error
	response := toPublicWorkshop(ws)
	response.Photos = makeWorkshopPhotoResponses(photos)
	response.Capabilities = caps
	writeJSON(w, http.StatusOK, response)
}

// --- Previous-work photos ---

const (
	maxWorkshopPhotoBytes   = 10 << 20
	maxWorkshopPhotoCaption = 300
	workshopPhotoViewTTL    = 15 * time.Minute
)

var workshopPhotoTypes = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
}

// workshopPhotoResponse is the one photo shape public, owner and admin
// responses share. It carries IDs, never the Cloudinary public ID or a
// permanent URL: the frontend builds the content / view-url route from them.
type workshopPhotoResponse struct {
	ID         uint      `json:"id"`
	WorkshopID uint      `json:"workshop_id"`
	Caption    string    `json:"caption"`
	Format     string    `json:"format"`
	SizeBytes  int64     `json:"size_bytes"`
	CreatedAt  time.Time `json:"created_at"`
}

func makeWorkshopPhotoResponse(photo models.WorkshopPhoto) workshopPhotoResponse {
	return workshopPhotoResponse{
		ID:         photo.ID,
		WorkshopID: photo.WorkshopID,
		Caption:    photo.Caption,
		Format:     photo.Format,
		SizeBytes:  photo.SizeBytes,
		CreatedAt:  photo.CreatedAt,
	}
}

func makeWorkshopPhotoResponses(photos []models.WorkshopPhoto) []workshopPhotoResponse {
	rows := make([]workshopPhotoResponse, 0, len(photos))
	for _, photo := range photos {
		rows = append(rows, makeWorkshopPhotoResponse(photo))
	}
	return rows
}

// workshopPhotos lists a workshop's photos in upload (id) order.
func (h *Handler) workshopPhotos(workshopID uint) ([]models.WorkshopPhoto, error) {
	photos := make([]models.WorkshopPhoto, 0)
	err := h.DB.Where("workshop_id = ?", workshopID).Order("id").Find(&photos).Error
	return photos, err
}

// loadWorkshopPhoto loads the {photoId} photo, scoped to ws so a photo ID
// from another workshop never resolves here. Bad id → 400, missing → 404.
func (h *Handler) loadWorkshopPhoto(w http.ResponseWriter, r *http.Request, ws models.Workshop) (models.WorkshopPhoto, bool) {
	photoID, err := strconv.ParseUint(r.PathValue("photoId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid photo id")
		return models.WorkshopPhoto{}, false
	}
	var photo models.WorkshopPhoto
	if err := h.DB.Where("id = ? AND workshop_id = ?", photoID, ws.ID).First(&photo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "photo not found")
		} else {
			writeError(w, http.StatusInternalServerError, "could not load photo")
		}
		return models.WorkshopPhoto{}, false
	}
	return photo, true
}

func workshopPhotoPublicID(workshopID uint, format string) (string, error) {
	var suffix [16]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("factorymatch/workshops/%d/photos/%s.%s", workshopID, hex.EncodeToString(suffix[:]), format), nil
}

// uploadWorkshopPhoto stores one previous-work photo (multipart form,
// field "photo", optional "caption" of up to 300 characters). Owner only,
// 10 MB max, sniffed jpg/png/webp only. The asset is private Cloudinary
// (authenticated raw, like drawings and sample photos) at every workshop
// status; reads are authorized per request, never by URL possession.
func (h *Handler) uploadWorkshopPhoto(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	if ws.UserID != user.ID {
		writeError(w, http.StatusForbidden, "not your workshop")
		return
	}
	if h.drawingStorage == nil {
		writeError(w, http.StatusServiceUnavailable, "workshop photo storage is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxWorkshopPhotoBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "photo too large (max 10 MB)")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid photo upload")
		return
	}
	caption := r.FormValue("caption")
	if utf8.RuneCountInString(caption) > maxWorkshopPhotoCaption {
		writeError(w, http.StatusBadRequest, "caption must be 300 characters or fewer")
		return
	}
	file, header, err := r.FormFile("photo")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing photo file")
		return
	}
	defer file.Close()
	if header.Size > maxWorkshopPhotoBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "photo too large (max 10 MB)")
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, maxWorkshopPhotoBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read photo")
		return
	}
	if len(data) > maxWorkshopPhotoBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "photo too large (max 10 MB)")
		return
	}
	contentType := http.DetectContentType(data)
	format, ok := workshopPhotoTypes[contentType]
	if !ok {
		writeError(w, http.StatusBadRequest, "photo must be jpg, png or webp")
		return
	}
	filename := filepath.Base(strings.TrimSpace(header.Filename))
	if filename == "." || filename == "" || utf8.RuneCountInString(filename) > 255 {
		filename = "workshop-photo." + format
	}
	publicID, err := workshopPhotoPublicID(ws.ID, format)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not prepare photo upload")
		return
	}
	uploaded, err := h.drawingStorage.Upload(r.Context(), cloudinary.UploadRequest{
		PublicID: publicID, Filename: filename, ContentType: contentType, Data: data,
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "workshop photo storage upload failed")
		return
	}
	storedFormat := uploaded.Format
	if storedFormat == "" {
		storedFormat = format
	}
	photo := models.WorkshopPhoto{
		WorkshopID:         ws.ID,
		Caption:            caption,
		OriginalFilename:   filename,
		ContentType:        contentType,
		SizeBytes:          int64(len(data)),
		UploadedByID:       user.ID,
		CloudinaryPublicID: uploaded.PublicID,
		ResourceType:       uploaded.ResourceType,
		DeliveryType:       uploaded.DeliveryType,
		Format:             storedFormat,
	}
	if err := h.DB.Create(&photo).Error; err != nil {
		// The row is the only record of the asset; without it, remove the
		// upload rather than leave it untracked.
		_ = h.drawingStorage.Destroy(r.Context(), uploaded.PublicID)
		writeError(w, http.StatusInternalServerError, "could not save photo record")
		return
	}
	writeJSON(w, http.StatusCreated, makeWorkshopPhotoResponse(photo))
}

// listMyWorkshopPhotos lists the signed-in manufacturer's own photos, at
// any workshop status. Same earliest-workshop lookup as getMyWorkshop,
// including its 404 when they have not created one yet.
func (h *Handler) listMyWorkshopPhotos(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var ws models.Workshop
	if err := h.DB.Where("user_id = ?", user.ID).Order("id").First(&ws).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "no workshop yet")
			return
		}
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	photos, err := h.workshopPhotos(ws.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, makeWorkshopPhotoResponses(photos))
}

// listWorkshopPhotos lists an approved workshop's photos. Public — no auth needed.
func (h *Handler) listWorkshopPhotos(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	if !h.workshopIsPublic(ws) {
		writeError(w, http.StatusNotFound, "workshop not found")
		return
	}
	photos, err := h.workshopPhotos(ws.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, makeWorkshopPhotoResponses(photos))
}

// workshopPhotoContent is the stable public <img> URL: while the workshop
// is public it redirects to a fresh short-lived signed Cloudinary URL, so
// nothing in the page expires and every load re-checks the status. A
// workshop that is not public is a 404. no-store keeps a browser from
// reusing a redirect to an expired URL, or one minted before a suspension.
func (h *Handler) workshopPhotoContent(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	if !h.workshopIsPublic(ws) {
		writeError(w, http.StatusNotFound, "photo not found")
		return
	}
	photo, ok := h.loadWorkshopPhoto(w, r, ws)
	if !ok {
		return
	}
	if h.drawingStorage == nil {
		writeError(w, http.StatusServiceUnavailable, "workshop photo storage is not configured")
		return
	}
	expiresAt := time.Now().Add(workshopPhotoViewTTL).UTC()
	viewURL, err := h.drawingStorage.ViewURL(photo.CloudinaryPublicID, photo.Format, expiresAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create workshop photo view URL")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, viewURL, http.StatusFound)
}

// workshopPhotoViewURL returns a short-lived signed URL for the private
// reads — the owner or an admin, at any workshop status, like a sample
// photo. Everyone else gets 404, not 403: a pending workshop's existence
// is not confirmed. The route is authed() with no roles, so any active
// account reaches here and this handler authorizes.
func (h *Handler) workshopPhotoViewURL(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	if ws.UserID != user.ID && user.Role != models.RoleAdmin {
		writeError(w, http.StatusNotFound, "workshop not found")
		return
	}
	photo, ok := h.loadWorkshopPhoto(w, r, ws)
	if !ok {
		return
	}
	if h.drawingStorage == nil {
		writeError(w, http.StatusServiceUnavailable, "workshop photo storage is not configured")
		return
	}
	expiresAt := time.Now().Add(workshopPhotoViewTTL).UTC()
	viewURL, err := h.drawingStorage.ViewURL(photo.CloudinaryPublicID, photo.Format, expiresAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create workshop photo view URL")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"photo_id": photo.ID, "view_url": viewURL, "expires_at": expiresAt.Format(time.RFC3339),
	})
}

// deleteWorkshopPhoto deletes one photo: owner only. The Cloudinary asset
// goes first — a failure is 502 with the row kept, so the delete is
// retryable ("not found" already counts as success in Destroy); row-first
// would orphan the asset silently. Answers 204 with an empty body.
func (h *Handler) deleteWorkshopPhoto(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	if ws.UserID != user.ID {
		writeError(w, http.StatusForbidden, "not your workshop")
		return
	}
	photo, ok := h.loadWorkshopPhoto(w, r, ws)
	if !ok {
		return
	}
	if h.drawingStorage == nil {
		writeError(w, http.StatusServiceUnavailable, "workshop photo storage is not configured")
		return
	}
	if err := h.drawingStorage.Destroy(r.Context(), photo.CloudinaryPublicID); err != nil {
		writeError(w, http.StatusBadGateway, "workshop photo storage delete failed")
		return
	}
	if err := h.DB.Delete(&photo).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete photo")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
