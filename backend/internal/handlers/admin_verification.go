package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"factorymatch/internal/models"
)

// C.2 Administrator Verification and Access Management (admin only).
//
//	GET   /api/admin/workshops              listAdminWorkshops
//	GET   /api/admin/workshops/{id}         getAdminWorkshop
//	POST  /api/admin/workshops/{id}/verify  verifyWorkshop
//	GET   /api/admin/users                  listAdminUsers
//	PATCH /api/admin/users/{id}/status      updateAdminUserStatus
//
// Routes and role checks: handlers.go. Models: models.Workshop, models.User.

// C.2 Administrator Verification and Access Management.
// All routes are admin-only (enforced in RegisterRoutes).
// v1 reviews the workshop profile and its photos; verification
// documents (trade licence, BIN, TIN) are deferred.

type adminWorkshopResponse struct {
	models.Workshop
	OwnerName  string                  `json:"owner_name"`
	OwnerEmail string                  `json:"owner_email"`
	Photos     []workshopPhotoResponse `json:"photos,omitempty"`
}

var verificationStatuses = map[string]bool{
	"pending":              true,
	"under-review":         true,
	"correction-requested": true,
	"approved":             true,
	"rejected":             true,
}

// listAdminWorkshops is the verification queue. Optional ?status= filter,
// e.g. GET /api/admin/workshops?status=pending
func (h *Handler) listAdminWorkshops(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	q := h.DB.Model(&models.Workshop{}).Order("created_at")
	if status := r.URL.Query().Get("status"); status != "" {
		if !verificationStatuses[status] {
			writeError(w, http.StatusBadRequest, "invalid status filter")
			return
		}
		q = q.Where("verification_status = ?", status)
	}
	workshops := []models.Workshop{}
	if err := q.Find(&workshops).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	// Attach owner name/email in one extra query.
	ownerIDs := make([]uint, 0, len(workshops))
	for _, ws := range workshops {
		ownerIDs = append(ownerIDs, ws.UserID)
	}
	owners := map[uint]models.User{}
	if len(ownerIDs) > 0 {
		var users []models.User
		_ = h.DB.Where("id IN ?", ownerIDs).Find(&users).Error
		for _, u := range users {
			owners[u.ID] = u
		}
	}
	resp := make([]adminWorkshopResponse, 0, len(workshops))
	for _, ws := range workshops {
		owner := owners[ws.UserID]
		resp = append(resp, adminWorkshopResponse{
			Workshop:   ws,
			OwnerName:  owner.Name,
			OwnerEmail: owner.Email,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

// getAdminWorkshop returns one workshop with owner and photos for review.
func (h *Handler) getAdminWorkshop(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	var owner models.User
	_ = h.DB.First(&owner, ws.UserID).Error
	photos, _ := h.workshopPhotos(ws.ID)
	writeJSON(w, http.StatusOK, adminWorkshopResponse{
		Workshop:   ws,
		OwnerName:  owner.Name,
		OwnerEmail: owner.Email,
		Photos:     makeWorkshopPhotoResponses(photos),
	})
}

type verifyWorkshopRequest struct {
	Action string `json:"action"` // approve, reject, request-correction, start-review
	Note   string `json:"note"`
}

// verifyWorkshop applies one C.2 review action. Verified and
// VerificationStatus always change together: only "approve" sets
// Verified=true, every other action clears it.
func (h *Handler) verifyWorkshop(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	admin, ok := currentUser(w, r)
	if !ok {
		return
	}
	ws, ok := h.loadWorkshop(w, r)
	if !ok {
		return
	}
	var req verifyWorkshopRequest
	if !readJSON(w, r, &req) {
		return
	}
	req.Note = strings.TrimSpace(req.Note)

	switch req.Action {
	case "approve":
		now := time.Now()
		ws.Verified = true
		ws.VerificationStatus = "approved"
		ws.VerificationNote = req.Note
		ws.VerifiedBy = &admin.ID
		ws.VerifiedAt = &now
	case "reject", "request-correction":
		if req.Note == "" {
			writeError(w, http.StatusBadRequest, "note is required for this action")
			return
		}
		ws.Verified = false
		ws.VerificationNote = req.Note
		ws.VerifiedBy = nil
		ws.VerifiedAt = nil
		if req.Action == "reject" {
			ws.VerificationStatus = "rejected"
		} else {
			ws.VerificationStatus = "correction-requested"
		}
	case "start-review":
		if ws.VerificationStatus == "approved" {
			writeError(w, http.StatusConflict, "workshop already approved")
			return
		}
		ws.VerificationStatus = "under-review"
	default:
		writeError(w, http.StatusBadRequest,
			"action must be approve, reject, request-correction or start-review")
		return
	}

	if err := h.DB.Save(&ws).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update workshop")
		return
	}
	writeJSON(w, http.StatusOK, ws)
}

// --- Access management ---

// listAdminUsers lists accounts, optional ?role= and ?status= filters.
func (h *Handler) listAdminUsers(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	q := h.DB.Model(&models.User{}).Order("created_at")
	if role := r.URL.Query().Get("role"); role != "" {
		if role != string(models.RoleBuyer) &&
			role != string(models.RoleManufacturer) &&
			role != string(models.RoleAdmin) {
			writeError(w, http.StatusBadRequest, "invalid role filter")
			return
		}
		q = q.Where("role = ?", role)
	}
	if status := r.URL.Query().Get("status"); status != "" {
		if status != string(models.StatusActive) &&
			status != string(models.StatusPending) &&
			status != string(models.StatusSuspended) {
			writeError(w, http.StatusBadRequest, "invalid status filter")
			return
		}
		q = q.Where("status = ?", status)
	}
	users := []models.User{}
	if err := q.Find(&users).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

type updateUserStatusRequest struct {
	Status string `json:"status"` // active or suspended
}

// updateAdminUserStatus suspends or reactivates an account. Admins
// cannot be suspended, and an admin cannot suspend themselves.
func (h *Handler) updateAdminUserStatus(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	admin, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	var req updateUserStatusRequest
	if !readJSON(w, r, &req) {
		return
	}
	if req.Status != string(models.StatusActive) &&
		req.Status != string(models.StatusSuspended) {
		writeError(w, http.StatusBadRequest, "status must be active or suspended")
		return
	}
	var user models.User
	if err := h.DB.First(&user, id).Error; err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if user.Role == models.RoleAdmin {
		writeError(w, http.StatusForbidden, "admin accounts cannot be suspended")
		return
	}
	if user.ID == admin.ID {
		writeError(w, http.StatusForbidden, "cannot change your own status")
		return
	}
	user.Status = models.AccountStatus(req.Status)
	if err := h.DB.Save(&user).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not update user")
		return
	}
	writeJSON(w, http.StatusOK, user)
}
