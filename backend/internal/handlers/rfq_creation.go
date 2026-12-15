package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"factorymatch/internal/models"
)

// rfqDraftRequest contains the fields accepted
// when creating or editing a draft RFQ.
type rfqDraftRequest struct {
	Title               string    `json:"title"`
	Process             string    `json:"process"`
	Material            string    `json:"material"`
	Quantity            int       `json:"quantity"`
	Dimensions          string    `json:"dimensions"`
	Tolerances          string    `json:"tolerances"`
	SpecialInstructions string    `json:"special_instructions"`
	DeliveryLocation    string    `json:"delivery_location"`
	Deadline            time.Time `json:"deadline"`
}

func (h *Handler) getBuyerRFQ(w http.ResponseWriter, r *http.Request) {
	user, ok := h.activeInvitationUser(w, r, models.RoleBuyer)
	if !ok {
		return
	}
	if rfq, ok := h.loadOwnedRFQ(w, r, user); ok {
		writeJSON(w, http.StatusOK, rfq)
	}
}

// createRFQDraft creates a draft RFQ for
// the authenticated buyer.
func (h *Handler) createRFQDraft(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}

	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	var req rfqDraftRequest

	if !readJSON(w, r, &req) {
		return
	}

	if req.Quantity < 0 {
		writeError(w, http.StatusBadRequest,
			"quantity cannot be negative")
		return
	}

	rfq := models.RFQ{
		BuyerID:             user.ID,
		Title:               strings.TrimSpace(req.Title),
		Process:             strings.TrimSpace(req.Process),
		Material:            strings.TrimSpace(req.Material),
		Quantity:            req.Quantity,
		Dimensions:          strings.TrimSpace(req.Dimensions),
		Tolerances:          strings.TrimSpace(req.Tolerances),
		SpecialInstructions: strings.TrimSpace(req.SpecialInstructions),
		DeliveryLocation:    strings.TrimSpace(req.DeliveryLocation),
		Deadline:            req.Deadline,
		Status:              models.RFQDraft,
	}

	if err := h.DB.WithContext(r.Context()).
		Create(&rfq).Error; err != nil {
		writeError(w, http.StatusInternalServerError,
			"could not create RFQ draft")
		return
	}

	writeJSON(w, http.StatusCreated, rfq)
}

var errRFQNotDraft = errors.New("RFQ is not a draft")

// loadOwnedRFQDraft retrieves and locks the buyer's draft RFQ.
func loadOwnedRFQDraft(tx *gorm.DB, id uint64, buyerID uint) (models.RFQ, error) {
	var rfq models.RFQ

	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND buyer_id = ?", id, buyerID).
		First(&rfq).Error

	if err != nil {
		return rfq, err
	}

	if rfq.Status != models.RFQDraft {
		return rfq, errRFQNotDraft
	}

	return rfq, nil
}

// writeRFQDraftError handles errors when editing or publishing.
func writeRFQDraftError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, http.StatusNotFound, "RFQ not found")
	case errors.Is(err, errRFQNotDraft):
		writeError(w, http.StatusConflict, "RFQ is not a draft")
	default:
		writeError(w, http.StatusInternalServerError, "database error")
	}
}

// updateRFQDraft updates an existing draft owned by the buyer.
func (h *Handler) updateRFQDraft(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}

	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid RFQ ID")
		return
	}

	var req rfqDraftRequest

	if !readJSON(w, r, &req) {
		return
	}

	if req.Quantity < 0 {
		writeError(w, http.StatusBadRequest,
			"quantity cannot be negative")
		return
	}

	var rfq models.RFQ

	err = h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var err error
		rfq, err = loadOwnedRFQDraft(tx, id, user.ID)
		if err != nil {
			return err
		}

		rfq.Title = strings.TrimSpace(req.Title)
		rfq.Process = strings.TrimSpace(req.Process)
		rfq.Material = strings.TrimSpace(req.Material)
		rfq.Quantity = req.Quantity
		rfq.Dimensions = strings.TrimSpace(req.Dimensions)
		rfq.Tolerances = strings.TrimSpace(req.Tolerances)
		rfq.SpecialInstructions = strings.TrimSpace(req.SpecialInstructions)
		rfq.DeliveryLocation = strings.TrimSpace(req.DeliveryLocation)
		rfq.Deadline = req.Deadline

		return tx.Save(&rfq).Error
	})

	if err != nil {
		writeRFQDraftError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, rfq)
}

// validateRFQForPublish checks whether the draft is complete.
func validateRFQForPublish(rfq models.RFQ, now time.Time) string {
	if strings.TrimSpace(rfq.Title) == "" {
		return "title is required"
	}

	if strings.TrimSpace(rfq.Process) == "" {
		return "process is required"
	}

	if strings.TrimSpace(rfq.Material) == "" {
		return "material is required"
	}

	if rfq.Quantity <= 0 {
		return "quantity must be greater than zero"
	}

	if strings.TrimSpace(rfq.Dimensions) == "" {
		return "dimensions are required"
	}

	if strings.TrimSpace(rfq.Tolerances) == "" &&
		strings.TrimSpace(rfq.SpecialInstructions) == "" {
		return "tolerances or special instructions are required"
	}

	if strings.TrimSpace(rfq.DeliveryLocation) == "" {
		return "delivery location is required"
	}

	if !rfq.Deadline.After(now) {
		return "quotation deadline must be in the future"
	}

	return ""
}

var errRFQInvalidDraft = errors.New("RFQ validation failed")

// publishRFQ validates and publishes the buyer's draft.
func (h *Handler) publishRFQ(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}

	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid RFQ ID")
		return
	}

	var rfq models.RFQ
	var validationMessage string

	err = h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var err error
		rfq, err = loadOwnedRFQDraft(tx, id, user.ID)
		if err != nil {
			return err
		}

		validationMessage = validateRFQForPublish(rfq, time.Now())

		if validationMessage != "" {
			return errRFQInvalidDraft
		}

		rfq.Status = models.RFQOpen

		return tx.Save(&rfq).Error
	})

	if errors.Is(err, errRFQInvalidDraft) {
		writeError(w, http.StatusBadRequest, validationMessage)
		return
	}

	if err != nil {
		writeRFQDraftError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, rfq)
}
