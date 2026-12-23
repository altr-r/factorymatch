package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"gorm.io/gorm"

	"factorymatch/internal/geocoding"
	"factorymatch/internal/models"
)

// 1.2 Manufacturer Workshop Profile.
//
//	POST /api/workshops              createWorkshop
//	GET  /api/manufacturer/workshop  getMyWorkshop
//	GET  /api/workshops/{id}         getWorkshop
//	PUT  /api/workshops/{id}         updateWorkshop
//	GET  /api/workshops/{id}/public  getPublicWorkshop
//
// Photos: workshop_photos.go. loadWorkshop and workshopIsPublic are shared
// with C.2, 1.3 and 1.5. Routes: handlers.go.

// workshopGeocoder is the slice of the Nominatim client 1.2 needs.
type workshopGeocoder interface {
	Geocode(ctx context.Context, address string) (geocoding.Result, error)
}

// applyGeocode resolves ws.Address via Nominatim and stores the result on
// ws. Fail-soft by design: any provider failure clears the structured
// location and the profile still saves — a workshop save never blocks on
// a third-party courtesy service, and stale coordinates never survive an
// address change.
func (h *Handler) applyGeocode(ctx context.Context, ws *models.Workshop) {
	ws.District, ws.Division = "", ""
	ws.Latitude, ws.Longitude, ws.GeocodedAt = nil, nil, nil
	if h.geocoder == nil {
		return
	}
	result, err := h.geocoder.Geocode(ctx, ws.Address)
	if err != nil {
		log.Printf("workshop geocode %q: %v", ws.Address, err)
		return
	}
	now := time.Now().UTC()
	ws.District = result.District
	ws.Division = result.Division
	ws.Latitude = &result.Latitude
	ws.Longitude = &result.Longitude
	ws.GeocodedAt = &now
}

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
	h.applyGeocode(r.Context(), &ws)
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
	addressChanged := req.Address != ws.Address
	ws.Name = req.Name
	ws.Address = req.Address
	ws.ContactDetails = req.ContactDetails
	ws.OperatingLocations = req.OperatingLocations
	ws.Description = req.Description
	if addressChanged {
		h.applyGeocode(r.Context(), &ws)
	}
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
	District           string                  `json:"district"`
	Division           string                  `json:"division"`
	Latitude           *float64                `json:"latitude"`
	Longitude          *float64                `json:"longitude"`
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
		District:           ws.District,
		Division:           ws.Division,
		Latitude:           ws.Latitude,
		Longitude:          ws.Longitude,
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
