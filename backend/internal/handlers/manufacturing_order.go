package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"

	"factorymatch/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 3.5 Manufacturing Order Generation.
//
//	GET   /api/orders/{id}          getManufacturingOrder
//	PATCH /api/orders/{id}/confirm  confirmManufacturingOrder
//
// No POST /api/orders exists, by design: ensureAwardOrder runs inside the
// 3.4 award transaction (supplier_award.go) so award and order are atomic.
// Shared order access: order_access.go. Routes: handlers.go.

const awaitingConfirmation = "awaiting-confirmation"
const inProduction = "in-production"

var errOrderConfirmationClosed = errors.New("this order is no longer awaiting confirmation")

func awardOrder(tx *gorm.DB, award models.SupplierAward) *gorm.DB {
	return tx.Where("rfq_id = ? AND quotation_id = ? AND buyer_id = ? AND workshop_id = ?",
		award.RFQID, award.QuotationID, award.BuyerID, award.WorkshopID)
}

// The caller locks the RFQ so a repeated award can safely recover an older
// award's missing order without creating a duplicate or resending email.
// sampleRequired is read only when the order is created. A repeated award
// call never changes it on an existing order.
func ensureAwardOrder(tx *gorm.DB, rfq models.RFQ, award models.SupplierAward, sampleRequired bool) (models.ManufacturingOrder, error) {
	var quote models.Quotation
	if err := tx.First(&quote, award.QuotationID).Error; err != nil {
		return models.ManufacturingOrder{}, err
	}
	snapshot, err := specificationSnapshot(tx, rfq, quote)
	if err != nil {
		return models.ManufacturingOrder{}, err
	}
	delivery := strings.TrimSpace(rfq.DeliveryLocation)
	agreedDeliveryDate := award.CreatedAt.AddDate(0, 0, quote.LeadTimeDays).UTC()

	var order models.ManufacturingOrder
	err = awardOrder(tx, award).First(&order).Error
	if err == nil {
		if order.Status != awaitingConfirmation || order.SpecificationSnapshot != "" {
			return order, nil
		}
		updates := map[string]any{
			"spec_version": quote.Version, "specification_snapshot": snapshot,
			"delivery_requirements": delivery, "agreed_delivery_date": agreedDeliveryDate,
			"buyer_confirmed": false,
		}
		if err := tx.Model(&order).Updates(updates).Error; err != nil {
			return order, err
		}
		order.SpecVersion = quote.Version
		order.SpecificationSnapshot = snapshot
		order.DeliveryRequirements = delivery
		order.AgreedDeliveryDate = &agreedDeliveryDate
		order.BuyerConfirmed = false
		return order, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return order, err
	}
	order = models.ManufacturingOrder{
		RFQID: award.RFQID, QuotationID: quote.ID, BuyerID: award.BuyerID, WorkshopID: award.WorkshopID,
		PriceBDT: quote.PriceBDT, Quantity: quote.Quantity, SpecVersion: quote.Version,
		SpecificationSnapshot: snapshot, DeliveryRequirements: delivery, AgreedDeliveryDate: &agreedDeliveryDate,
		BuyerConfirmed: false, SampleRequired: sampleRequired, Status: awaitingConfirmation,
	}
	err = tx.Create(&order).Error
	return order, err
}

func specificationSnapshot(tx *gorm.DB, rfq models.RFQ, quote models.Quotation) (string, error) {
	var drawings []models.RFQDrawing
	if err := tx.Where("rfq_id = ?", rfq.ID).Order("drawing_key ASC, revision DESC").Find(&drawings).Error; err != nil {
		return "", err
	}
	latest := map[string]models.RFQDrawing{}
	for _, drawing := range drawings {
		if current, ok := latest[drawing.DrawingKey]; !ok || drawing.Revision > current.Revision {
			latest[drawing.DrawingKey] = drawing
		}
	}
	keys := make([]string, 0, len(latest))
	for key := range latest {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	type drawingSnapshot struct {
		ID       uint   `json:"id"`
		Key      string `json:"key"`
		Name     string `json:"name"`
		Revision int    `json:"revision"`
	}
	drawingRows := make([]drawingSnapshot, 0, len(keys))
	for _, key := range keys {
		d := latest[key]
		drawingRows = append(drawingRows, drawingSnapshot{ID: d.ID, Key: d.DrawingKey, Name: d.Name, Revision: d.Revision})
	}
	payload := map[string]any{
		"version": 1,
		"rfq": map[string]any{
			"title": rfq.Title, "process": rfq.Process, "material": rfq.Material,
			"quantity": rfq.Quantity, "dimensions": rfq.Dimensions,
			"tolerances": rfq.Tolerances, "special_instructions": rfq.SpecialInstructions,
		},
		"quotation": map[string]any{
			"id": quote.ID, "version": quote.Version, "quantity": quote.Quantity,
			"lead_time_days": quote.LeadTimeDays,
		},
		"drawings": drawingRows,
	}
	encoded, err := json.Marshal(payload)
	return string(encoded), err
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

type manufacturingOrderDetail struct {
	models.ManufacturingOrder
	RFQTitle         string `json:"rfq_title"`
	WorkshopName     string `json:"workshop_name"`
	BuyerName        string `json:"buyer_name"`
	QuotationVersion int    `json:"quotation_version"`
	LeadTimeDays     int    `json:"lead_time_days"`
	Conditions       string `json:"conditions"`
}

func (h *Handler) getManufacturingOrder(w http.ResponseWriter, r *http.Request) {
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
	database := h.DB.WithContext(r.Context())
	var order models.ManufacturingOrder
	if err := productionOrderScope(database, user).Where("manufacturing_orders.id = ?", id).First(&order).Error; err != nil {
		writeMilestoneError(w, err)
		return
	}
	var rfq models.RFQ
	var workshop models.Workshop
	var buyer models.User
	var quote models.Quotation
	for _, load := range []struct {
		dest any
		id   uint
	}{
		{&rfq, order.RFQID}, {&workshop, order.WorkshopID},
		{&buyer, order.BuyerID}, {&quote, order.QuotationID},
	} {
		if err := database.First(load.dest, load.id).Error; err != nil {
			writeMilestoneError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, manufacturingOrderDetail{
		ManufacturingOrder: order, RFQTitle: rfq.Title, WorkshopName: workshop.Name,
		BuyerName: buyer.Name, QuotationVersion: quote.Version,
		LeadTimeDays: quote.LeadTimeDays, Conditions: quote.Conditions,
	})
}
