package handlers

import (
	"net/http"

	"factorymatch/internal/models"
)

// listBuyerRFQHistory returns all RFQs
// belonging to the authenticated buyer.
func (h *Handler) listBuyerRFQHistory(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}

	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	rfqs := make([]models.RFQ, 0)

	err := h.DB.WithContext(r.Context()).
		Where("buyer_id = ?", user.ID).
		Order("created_at DESC, id DESC").
		Find(&rfqs).Error

	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not retrieve RFQ history")
		return
	}

	writeJSON(w, http.StatusOK, rfqs)
}
