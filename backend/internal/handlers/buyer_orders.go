package handlers

import (
	"net/http"

	"factorymatch/internal/models"
)

// listBuyerOrderHistory returns all manufacturing orders
// belonging to the authenticated buyer.
func (h *Handler) listBuyerOrderHistory(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}

	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	orders := make([]models.ManufacturingOrder, 0)

	err := h.DB.WithContext(r.Context()).
		Where("buyer_id = ?", user.ID).
		Order("created_at DESC, id DESC").
		Find(&orders).Error

	if err != nil {
		writeError(w, http.StatusInternalServerError,
			"could not retrieve manufacturing order history")
		return
	}

	writeJSON(w, http.StatusOK, orders)
}
