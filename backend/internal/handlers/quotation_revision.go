package handlers

import (
	"errors"
	"net/http"
	"time"

	"factorymatch/internal/models"
	"factorymatch/internal/services"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	errNoQuotation      = errors.New("no quotation has been submitted")
	errAlreadyWithdrawn = errors.New("quotation is already withdrawn")
)

type withdrawQuotationInput struct {
	ExpectedVersion int `json:"expected_version"`
}

type quotationHistoryResponse struct {
	Quotations []models.Quotation `json:"quotations"`
}

// FAC-40: Withdraw the latest quotation.
func (h *Handler) withdrawInvitationQuotation(
	w http.ResponseWriter,
	r *http.Request,
) {
	user, ok := h.activeInvitationUser(
		w, r, models.RoleManufacturer,
	)
	if !ok {
		return
	}

	id, ok := rfqIDFromPath(w, r)
	if !ok {
		return
	}

	var input withdrawQuotationInput
	if !readJSON(w, r, &input) {
		return
	}

	if input.ExpectedVersion <= 0 {
		writeError(w, http.StatusBadRequest,
			"expected_version must be positive")
		return
	}

	var withdrawn models.Quotation

	err := h.DB.WithContext(r.Context()).Transaction(
		func(tx *gorm.DB) error {
			invitation, err := ownQuotationInvitation(
				tx, id, user.ID,
			)
			if err != nil {
				return err
			}

			lock := clause.Locking{Strength: "UPDATE"}

			var rfq models.RFQ
			if err := tx.Clauses(lock).
				First(&rfq, invitation.RFQID).Error; err != nil {
				return err
			}

			if err := tx.First(&invitation, id).Error; err != nil {
				return err
			}

			if invitation.Status != models.InviteAccepted {
				return errQuotationInvitation
			}

			var workshop models.Workshop
			if err := tx.Clauses(lock).
				First(&workshop, invitation.WorkshopID).Error; err != nil {
				return err
			}

			if err := tx.Clauses(lock).
				First(&user, user.ID).Error; err != nil {
				return err
			}

			if workshop.UserID != user.ID ||
				!workshopEligible(workshop, user) {
				return errQuotationInvitation
			}

			if err := services.ValidateQuotationWindow(
				rfq, time.Now(),
			); err != nil {
				return err
			}

			latest, err := latestInvitationQuotation(
				tx, invitation,
			)
			if err != nil {
				return err
			}

			if latest == nil {
				return errNoQuotation
			}

			if latest.Version != input.ExpectedVersion {
				return errQuotationChanged
			}

			if latest.Withdrawn {
				return errAlreadyWithdrawn
			}

			// Preserve previous submissions.
			// Record withdrawal as the next version.
			withdrawn = *latest
			withdrawn.ID = 0
			withdrawn.Version++
			withdrawn.Withdrawn = true
			withdrawn.CreatedAt = time.Time{}

			return tx.Create(&withdrawn).Error
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, errNoQuotation):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, errAlreadyWithdrawn):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeInvitationQuotationError(w, err)
		}
		return
	}

	writeJSON(w, http.StatusOK, invitationQuotationView{
		Quotation: &withdrawn,
		CanSubmit: true,
	})
}

// FAC-40: Manufacturer views its own quotation history.
func (h *Handler) listManufacturerQuotationHistory(
	w http.ResponseWriter,
	r *http.Request,
) {
	user, ok := h.activeInvitationUser(
		w, r, models.RoleManufacturer,
	)
	if !ok {
		return
	}

	id, ok := rfqIDFromPath(w, r)
	if !ok {
		return
	}

	tx := h.DB.WithContext(r.Context())

	invitation, err := ownQuotationInvitation(
		tx, id, user.ID,
	)
	if err != nil {
		writeInvitationQuotationError(w, err)
		return
	}

	quotations := []models.Quotation{}

	err = tx.Where(
		"rfq_id = ? AND workshop_id = ?",
		invitation.RFQID,
		invitation.WorkshopID,
	).
		Order("version DESC, created_at DESC, id DESC").
		Find(&quotations).Error

	if err != nil {
		writeError(w, http.StatusInternalServerError,
			"could not load quotation history")
		return
	}

	writeJSON(w, http.StatusOK, quotationHistoryResponse{
		Quotations: quotations,
	})
}

// FAC-40: Buyer views quotation history for an owned RFQ.
func (h *Handler) listBuyerQuotationHistory(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !h.requireDB(w) {
		return
	}

	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	if user.Role != models.RoleBuyer ||
		user.Status != models.StatusActive {
		writeError(w, http.StatusForbidden, "active buyer required")
		return
	}

	id, ok := rfqIDFromPath(w, r)
	if !ok {
		return
	}

	tx := h.DB.WithContext(r.Context())

	var rfq models.RFQ

	err := tx.Where(
		"id = ? AND buyer_id = ?",
		id, user.ID,
	).First(&rfq).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "RFQ not found")
		} else {
			writeError(w, http.StatusInternalServerError,
				"could not load RFQ")
		}
		return
	}

	quotations := []models.Quotation{}

	err = tx.Where("rfq_id = ?", rfq.ID).
		Order("workshop_id ASC, version DESC, created_at DESC, id DESC").
		Find(&quotations).Error

	if err != nil {
		writeError(w, http.StatusInternalServerError,
			"could not load quotation history")
		return
	}

	writeJSON(w, http.StatusOK, quotationHistoryResponse{
		Quotations: quotations,
	})
}
