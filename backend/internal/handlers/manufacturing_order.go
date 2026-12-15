package handlers

import (
	"errors"
	"net/http"

	"factorymatch/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const awaitingConfirmation = "awaiting-confirmation"
const inProduction = "in-production"

var errOrderConfirmationClosed = errors.New("this order is no longer awaiting confirmation")

func awardOrder(tx *gorm.DB, award models.SupplierAward) *gorm.DB {
	return tx.Where("rfq_id = ? AND quotation_id = ? AND buyer_id = ? AND workshop_id = ?",
		award.RFQID, award.QuotationID, award.BuyerID, award.WorkshopID)
}

// The caller locks the RFQ so a repeated award can safely recover an older
// award's missing order without creating a duplicate or resending email.
func ensureAwardOrder(tx *gorm.DB, rfq models.RFQ, award models.SupplierAward) (models.ManufacturingOrder, error) {
	var order models.ManufacturingOrder
	if err := awardOrder(tx, award).First(&order).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		return order, err
	}
	var quote models.Quotation
	if err := tx.First(&quote, award.QuotationID).Error; err != nil {
		return order, err
	}
	order = models.ManufacturingOrder{
		RFQID: award.RFQID, QuotationID: quote.ID, BuyerID: award.BuyerID, WorkshopID: award.WorkshopID,
		PriceBDT: quote.PriceBDT, Quantity: quote.Quantity, DeliveryRequirements: rfq.DeliveryLocation,
		BuyerConfirmed: true, Status: awaitingConfirmation,
	}
	err := tx.Create(&order).Error
	return order, err
}

func (h *Handler) confirmManufacturingOrder(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := productionUser(w, r)
	if !ok {
		return
	}
	id, ok := productionID(w, r, "id")
	if !ok {
		return
	}
	var order models.ManufacturingOrder
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		err := productionOrderScope(tx, user).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("manufacturing_orders.id = ?", id).First(&order).Error
		if err != nil {
			return err
		}
		if order.Status == inProduction && order.BuyerConfirmed && order.WorkshopConfirmed {
			return nil
		}
		if order.Status != awaitingConfirmation {
			return errOrderConfirmationClosed
		}
		if user.Role == models.RoleBuyer {
			order.BuyerConfirmed = true
		} else {
			order.WorkshopConfirmed = true
		}
		if order.BuyerConfirmed && order.WorkshopConfirmed {
			order.Status = inProduction
		}
		return tx.Model(&order).Updates(map[string]any{
			"buyer_confirmed": order.BuyerConfirmed, "workshop_confirmed": order.WorkshopConfirmed, "status": order.Status,
		}).Error
	})
	switch {
	case errors.Is(err, errOrderConfirmationClosed):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeMilestoneError(w, err)
	default:
		writeJSON(w, http.StatusOK, order)
	}
}
