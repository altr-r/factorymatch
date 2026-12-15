package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"factorymatch/internal/models"
	"factorymatch/internal/services"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	errQuotationInvitation = errors.New("an accepted invitation from an approved workshop is required")
	errQuotationChanged    = errors.New("quotation changed, refresh before saving another version")
	errQuotationValidity   = errors.New("quotation validity must be in the future")
)

type quotationInput struct {
	PriceBDT        int64     `json:"price_bdt"`
	Quantity        int       `json:"quantity"`
	LeadTimeDays    int       `json:"lead_time_days"`
	ValidUntil      time.Time `json:"valid_until"`
	Conditions      string    `json:"conditions"`
	ExpectedVersion int       `json:"expected_version"`
}

type invitationQuotationView struct {
	Quotation *models.Quotation `json:"quotation"`
	CanSubmit bool              `json:"can_submit"`
}

func ownQuotationInvitation(tx *gorm.DB, id, userID uint) (models.RFQInvitation, error) {
	var invitation models.RFQInvitation
	err := tx.Where("rfq_invitations.id = ?", id).
		Where("EXISTS (SELECT 1 FROM workshops WHERE workshops.id = rfq_invitations.workshop_id AND workshops.user_id = ?)", userID).
		First(&invitation).Error
	return invitation, err
}

func latestInvitationQuotation(tx *gorm.DB, invitation models.RFQInvitation) (*models.Quotation, error) {
	var quote models.Quotation
	err := tx.Where("rfq_id = ? AND workshop_id = ?", invitation.RFQID, invitation.WorkshopID).
		Order("version DESC, created_at DESC, id DESC").First(&quote).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &quote, err
}

func (h *Handler) getInvitationQuotation(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleManufacturer)
	if !ok {
		return
	}
	id, ok := rfqIDFromPath(w, r)
	if !ok {
		return
	}
	tx := h.DB.WithContext(r.Context())
	invitation, err := ownQuotationInvitation(tx, id, user.ID)
	if err != nil {
		writeInvitationQuotationError(w, err)
		return
	}
	var rfq models.RFQ
	if err = tx.First(&rfq, invitation.RFQID).Error; err != nil {
		writeInvitationQuotationError(w, err)
		return
	}
	var workshop models.Workshop
	if err = tx.First(&workshop, invitation.WorkshopID).Error; err != nil {
		writeInvitationQuotationError(w, err)
		return
	}
	quote, err := latestInvitationQuotation(tx, invitation)
	if err != nil {
		writeInvitationQuotationError(w, err)
		return
	}
	canSubmit := invitation.Status == models.InviteAccepted && workshopEligible(workshop, user) &&
		services.ValidateQuotationWindow(rfq, time.Now()) == nil
	writeJSON(w, http.StatusOK, invitationQuotationView{Quotation: quote, CanSubmit: canSubmit})
}

func (h *Handler) submitInvitationQuotation(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleManufacturer)
	if !ok {
		return
	}
	id, ok := rfqIDFromPath(w, r)
	if !ok {
		return
	}
	var input quotationInput
	if !readJSON(w, r, &input) {
		return
	}
	input.Conditions = strings.TrimSpace(input.Conditions)
	if input.PriceBDT <= 0 || input.PriceBDT > 9_007_199_254_740_991 || input.Quantity <= 0 ||
		input.LeadTimeDays <= 0 || input.ExpectedVersion < 0 || utf8.RuneCountInString(input.Conditions) > 2000 {
		writeError(w, http.StatusBadRequest, "enter a positive price, quantity and lead time, with conditions up to 2000 characters")
		return
	}

	var quote models.Quotation
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		invitation, err := ownQuotationInvitation(tx, id, user.ID)
		if err != nil {
			return err
		}
		lock := clause.Locking{Strength: "UPDATE"}
		var rfq models.RFQ
		if err := tx.Clauses(lock).First(&rfq, invitation.RFQID).Error; err != nil {
			return err
		}
		if err := tx.First(&invitation, id).Error; err != nil {
			return err
		}
		if invitation.Status != models.InviteAccepted {
			return errQuotationInvitation
		}
		var workshop models.Workshop
		if err := tx.Clauses(lock).First(&workshop, invitation.WorkshopID).Error; err != nil {
			return err
		}
		if err := tx.Clauses(lock).First(&user, user.ID).Error; err != nil {
			return err
		}
		if workshop.UserID != user.ID || !workshopEligible(workshop, user) {
			return errQuotationInvitation
		}
		now := time.Now()
		if err := services.ValidateQuotationWindow(rfq, now); err != nil {
			return err
		}
		if !input.ValidUntil.After(now) {
			return errQuotationValidity
		}
		latest, err := latestInvitationQuotation(tx, invitation)
		if err != nil {
			return err
		}
		version := 0
		if latest != nil {
			version = latest.Version
		}
		if input.ExpectedVersion != version {
			return errQuotationChanged
		}
		quote = models.Quotation{
			RFQID: rfq.ID, WorkshopID: workshop.ID, Version: version + 1,
			Quantity: input.Quantity, PriceBDT: input.PriceBDT, LeadTimeDays: input.LeadTimeDays,
			ValidUntil: input.ValidUntil, Conditions: input.Conditions,
		}
		return tx.Create(&quote).Error
	})
	if err != nil {
		writeInvitationQuotationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, invitationQuotationView{Quotation: &quote, CanSubmit: true})
}

func writeInvitationQuotationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, http.StatusNotFound, "invitation or RFQ not found")
	case errors.Is(err, errQuotationInvitation):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, errQuotationValidity):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrRFQNotOpen), errors.Is(err, services.ErrRFQDeadline), errors.Is(err, errQuotationChanged):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "could not manage quotation")
	}
}
