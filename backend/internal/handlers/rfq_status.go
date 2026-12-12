package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"factorymatch/internal/models"
	"factorymatch/internal/services"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type rfqStatusResponse struct {
	RFQID               uint             `json:"rfq_id"`
	Status              models.RFQStatus `json:"status"`
	Deadline            time.Time        `json:"deadline"`
	DeadlinePassed      bool             `json:"deadline_passed"`
	AcceptingQuotations bool             `json:"accepting_quotations"`
	UpdatedAt           time.Time        `json:"updated_at"`
}

func makeRFQStatusResponse(rfq models.RFQ, now time.Time) rfqStatusResponse {
	return rfqStatusResponse{
		RFQID: rfq.ID, Status: rfq.Status, Deadline: rfq.Deadline,
		DeadlinePassed:      !rfq.Deadline.IsZero() && !now.Before(rfq.Deadline),
		AcceptingQuotations: services.ValidateQuotationWindow(rfq, now) == nil,
		UpdatedAt:           rfq.UpdatedAt,
	}
}

// rfqStatusOwner validates the common buyer identity and RFQ path parameter.
func (h *Handler) rfqStatusOwner(w http.ResponseWriter, r *http.Request) (uint, uint, bool) {
	if !h.requireDB(w) {
		return 0, 0, false
	}
	user, ok := currentUser(w, r)
	if !ok {
		return 0, 0, false
	}
	if user.Role != models.RoleBuyer || user.Status != models.StatusActive {
		writeError(w, http.StatusForbidden, "active buyer account required")
		return 0, 0, false
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid RFQ id")
		return 0, 0, false
	}
	return uint(id), user.ID, true
}

func (h *Handler) getRFQStatus(w http.ResponseWriter, r *http.Request) {
	id, buyerID, ok := h.rfqStatusOwner(w, r)
	if !ok {
		return
	}
	var rfq models.RFQ
	err := h.DB.WithContext(r.Context()).Where("id = ? AND buyer_id = ?", id, buyerID).First(&rfq).Error
	if err != nil {
		writeRFQStatusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, makeRFQStatusResponse(rfq, time.Now()))
}

func (h *Handler) closeRFQ(w http.ResponseWriter, r *http.Request) {
	h.changeRFQStatus(w, r, models.RFQClosed)
}
func (h *Handler) cancelRFQ(w http.ResponseWriter, r *http.Request) {
	h.changeRFQStatus(w, r, models.RFQCancelled)
}

func (h *Handler) changeRFQStatus(w http.ResponseWriter, r *http.Request, to models.RFQStatus) {
	id, buyerID, ok := h.rfqStatusOwner(w, r)
	if !ok {
		return
	}
	var rfq models.RFQ
	// Serialize lifecycle writes with award/submission transactions using the
	// same RFQ row lock. Do not delete RFQs or their related records.
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND buyer_id = ?", id, buyerID).First(&rfq).Error; err != nil {
			return err
		}
		if err := services.ValidateRFQStatusChange(rfq.Status, to); err != nil {
			return err
		}
		if rfq.Status == to {
			return nil
		}
		return tx.Model(&rfq).Update("status", to).Error
	})
	if err != nil {
		writeRFQStatusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, makeRFQStatusResponse(rfq, time.Now()))
}

func writeRFQStatusError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, http.StatusNotFound, "RFQ not found")
	case errors.Is(err, services.ErrRFQTransition):
		writeError(w, http.StatusConflict, "invalid RFQ status transition")
	default:
		writeError(w, http.StatusInternalServerError, "could not manage RFQ status")
	}
}
