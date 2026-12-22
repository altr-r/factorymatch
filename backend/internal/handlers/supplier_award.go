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

var (
	errAwardExists   = errors.New("RFQ already has a supplier award")
	errAwardStale    = errors.New("select the latest quotation version")
	errAwardSupplier = errors.New("manufacturer is not eligible for award")
)

type awardResponse struct {
	RFQID              uint                  `json:"rfq_id"`
	Outcome            string                `json:"outcome"`
	Award              *models.SupplierAward `json:"award,omitempty"`
	ManufacturerName   string                `json:"manufacturer_name,omitempty"`
	OrderID            uint                  `json:"order_id,omitempty"`
	EmailNotifications *awardEmailSummary    `json:"email_notifications,omitempty"`
}

func (h *Handler) createSupplierAward(w http.ResponseWriter, r *http.Request) {
	id, buyerID, ok := h.rfqStatusOwner(w, r)
	if !ok {
		return
	}
	var input struct {
		QuotationID    uint `json:"quotation_id"`
		SampleRequired bool `json:"sample_required"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.QuotationID == 0 {
		writeError(w, 400, "quotation_id is required")
		return
	}
	var award models.SupplierAward
	var workshop models.Workshop
	var order models.ManufacturingOrder
	created := false
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var rfq models.RFQ
		// Match the 2.5 lock protocol. 3.1/3.2 writers must lock the same RFQ first.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND buyer_id = ?", id, buyerID).First(&rfq).Error; err != nil {
			return err
		}
		err := tx.Where("rfq_id = ?", id).First(&award).Error
		if err == nil {
			if award.QuotationID != input.QuotationID || rfq.Status != models.RFQAwarded {
				return errAwardExists
			}
			if err := tx.First(&workshop, award.WorkshopID).Error; err != nil {
				return err
			}
			// 3.5: order generation is atomic with the award (manufacturing_order.go).
			// 3.5: see ensureAwardOrder in manufacturing_order.go.
			order, err = ensureAwardOrder(tx, rfq, award, input.SampleRequired)
			return err
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var quote models.Quotation
		if err := tx.Where("id = ? AND rfq_id = ?", input.QuotationID, id).First(&quote).Error; err != nil {
			return err
		}
		if err := services.ValidateAwardEligibility(rfq, quote, time.Now()); err != nil {
			return err
		}
		var versions []models.Quotation
		if err := tx.Where("rfq_id = ? AND workshop_id = ?", id, quote.WorkshopID).Find(&versions).Error; err != nil {
			return err
		}
		latest := latestQuotationVersions(versions)
		if len(latest) != 1 || latest[0].ID != quote.ID {
			return errAwardStale
		}
		if err := tx.First(&workshop, quote.WorkshopID).Error; err != nil {
			return err
		}
		var manufacturer models.User
		if err := tx.First(&manufacturer, workshop.UserID).Error; err != nil {
			return err
		}
		if !workshopEligible(workshop, manufacturer) {
			return errAwardSupplier
		}
		award = models.SupplierAward{RFQID: id, QuotationID: quote.ID, WorkshopID: workshop.ID, BuyerID: buyerID}
		if err := tx.Create(&award).Error; err != nil {
			return err
		}
		if err := tx.Model(&rfq).Update("status", models.RFQAwarded).Error; err != nil {
			return err
		}
		order, err = ensureAwardOrder(tx, rfq, award, input.SampleRequired)
		if err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil {
		writeSupplierAwardError(w, err)
		return
	}
	status := http.StatusOK
	response := awardResponse{RFQID: id, Outcome: "awarded", Award: &award, ManufacturerName: workshop.Name, OrderID: order.ID}
	if created {
		status = http.StatusCreated
		response.EmailNotifications = h.notifySupplierAward(r.Context(), award, workshop.UserID)
	}
	writeJSON(w, status, response)
}

// GET exposes full award details to the owning buyer and selected supplier.
// Other manufacturers who submitted offers see only their own outcome.
func (h *Handler) getSupplierAward(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if user.Status != models.StatusActive {
		writeError(w, 403, "active account required")
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		writeError(w, 400, "invalid RFQ id")
		return
	}
	db := h.DB.WithContext(r.Context())
	var rfq models.RFQ
	var award models.SupplierAward
	query := db.Where("id = ?", uint(id))
	if user.Role == models.RoleBuyer {
		query = query.Where("buyer_id = ?", user.ID)
	} else {
		query = query.Where("EXISTS (SELECT 1 FROM quotations q JOIN workshops ws ON ws.id = q.workshop_id WHERE q.rfq_id = rfqs.id AND ws.user_id = ?)", user.ID)
	}
	if err := query.First(&rfq).Error; err != nil {
		writeSupplierAwardError(w, err)
		return
	}
	if err := db.Where("rfq_id = ?", rfq.ID).First(&award).Error; err != nil {
		writeSupplierAwardError(w, err)
		return
	}
	var workshop models.Workshop
	if err := db.First(&workshop, award.WorkshopID).Error; err != nil {
		writeSupplierAwardError(w, err)
		return
	}
	if user.Role == models.RoleManufacturer && workshop.UserID != user.ID {
		writeJSON(w, 200, awardResponse{RFQID: rfq.ID, Outcome: "not_selected"})
		return
	}
	outcome := "awarded"
	if user.Role == models.RoleManufacturer {
		outcome = "selected"
	}
	var order models.ManufacturingOrder
	if err := awardOrder(db, award).First(&order).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		writeSupplierAwardError(w, err)
		return
	}
	writeJSON(w, 200, awardResponse{RFQID: rfq.ID, Outcome: outcome, Award: &award, ManufacturerName: workshop.Name, OrderID: order.ID})
}

func writeSupplierAwardError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, 404, "RFQ, quotation or award not found")
	case errors.Is(err, services.ErrAwardRFQStatus), errors.Is(err, services.ErrAwardQuoteInvalid), errors.Is(err, errAwardExists), errors.Is(err, errAwardStale), errors.Is(err, errAwardSupplier):
		writeError(w, 409, err.Error())
	default:
		writeError(w, 500, "could not manage supplier award")
	}
}
