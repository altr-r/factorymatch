package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"factorymatch/internal/models"
	"factorymatch/internal/services"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// A compact order projection lets both participants find their own timelines.
type productionOrderItem struct {
	ID                    uint       `json:"id"`
	RFQID                 uint       `json:"rfq_id"`
	QuotationID           uint       `json:"quotation_id"`
	PriceBDT              int64      `json:"price_bdt"`
	Quantity              int        `json:"quantity"`
	SpecVersion           int        `json:"spec_version"`
	SpecificationSnapshot string     `json:"specification_snapshot"`
	DeliveryRequirements  string     `json:"delivery_requirements"`
	AgreedDeliveryDate    *time.Time `json:"agreed_delivery_date"`
	Status                string     `json:"status"`
	BuyerConfirmed        bool       `json:"buyer_confirmed"`
	WorkshopConfirmed     bool       `json:"workshop_confirmed"`
	SampleRequired        bool       `json:"sample_required"`
}

type milestoneView struct {
	models.Milestone
	EffectiveStatus string `json:"effective_status"`
}

func viewMilestone(m models.Milestone, now time.Time) milestoneView {
	return milestoneView{Milestone: m, EffectiveStatus: services.EffectiveMilestoneStatus(m, now)}
}

func productionUser(w http.ResponseWriter, r *http.Request) (models.User, bool) {
	user, ok := currentUser(w, r)
	if !ok {
		return user, false
	}
	if user.Status != models.StatusActive || (user.Role != models.RoleBuyer && user.Role != models.RoleManufacturer) {
		writeError(w, http.StatusForbidden, "active order participant required")
		return user, false
	}
	return user, true
}

func productionOrderScope(database *gorm.DB, user models.User) *gorm.DB {
	q := database.Model(&models.ManufacturingOrder{})
	if user.Role == models.RoleBuyer {
		return q.Where("manufacturing_orders.buyer_id = ?", user.ID)
	}
	return q.Where("EXISTS (SELECT 1 FROM workshops WHERE workshops.id = manufacturing_orders.workshop_id AND workshops.user_id = ?)", user.ID)
}

func productionID(w http.ResponseWriter, r *http.Request, key string) (uint, bool) {
	n, err := strconv.ParseUint(r.PathValue(key), 10, strconv.IntSize)
	if err != nil || n == 0 {
		writeError(w, http.StatusBadRequest, "invalid "+key)
		return 0, false
	}
	return uint(n), true
}

func (h *Handler) listProductionOrders(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := productionUser(w, r)
	if !ok {
		return
	}
	items := make([]productionOrderItem, 0)
	err := productionOrderScope(h.DB.WithContext(r.Context()), user).Select("id, rfq_id, quotation_id, price_bdt, quantity, spec_version, specification_snapshot, delivery_requirements, agreed_delivery_date, status, buyer_confirmed, workshop_confirmed, sample_required").Order("id DESC").Find(&items).Error
	if err != nil {
		writeMilestoneError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) listMilestones(w http.ResponseWriter, r *http.Request) {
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
	rows := make([]models.Milestone, 0)
	if err := database.Where("order_id = ?", id).Order("target_date ASC, id ASC").Find(&rows).Error; err != nil {
		writeMilestoneError(w, err)
		return
	}
	now := time.Now()
	views := make([]milestoneView, 0, len(rows))
	for _, row := range rows {
		views = append(views, viewMilestone(row, now))
	}
	writeJSON(w, http.StatusOK, views)
}

type milestoneCreateInput struct {
	Stage                  string    `json:"stage"`
	TargetDate             time.Time `json:"target_date"`
	Evidence               string    `json:"evidence"`
	RequiresSampleApproval bool      `json:"requires_sample_approval"`
}

type milestoneUpdateInput struct {
	Stage      *string    `json:"stage"`
	TargetDate *time.Time `json:"target_date"`
	Status     *string    `json:"status"`
	Evidence   *string    `json:"evidence"`
}

// Reject unknown fields, multiple JSON values and oversized requests.
func readMilestoneJSON(w http.ResponseWriter, r *http.Request, out any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		writeError(w, http.StatusBadRequest, "invalid milestone JSON")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid milestone JSON")
		return false
	}
	return true
}

// Lock the order before touching milestones. Features 3.5, 4.1 and 4.4
// must follow the same order-first protocol for relevant writes.
func lockProductionOrder(tx *gorm.DB, user models.User, id uint) (models.ManufacturingOrder, error) {
	var order models.ManufacturingOrder
	if err := productionOrderScope(tx, user).Clauses(clause.Locking{Strength: "UPDATE"}).Where("manufacturing_orders.id = ?", id).First(&order).Error; err != nil {
		return order, err
	}
	return order, services.ValidateProductionOrder(order)
}

func (h *Handler) createMilestone(w http.ResponseWriter, r *http.Request) {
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
	var input milestoneCreateInput
	if !readMilestoneJSON(w, r, &input) {
		return
	}
	m := models.Milestone{OrderID: id, Stage: input.Stage, TargetDate: input.TargetDate.UTC(), Evidence: input.Evidence, RequiresSampleApproval: input.RequiresSampleApproval, Status: services.MilestonePlanned}
	if err := services.ValidateMilestoneFields(&m); err != nil {
		writeMilestoneError(w, err)
		return
	}
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if _, err := lockProductionOrder(tx, user, id); err != nil {
			return err
		}
		return tx.Create(&m).Error
	})
	if err != nil {
		writeMilestoneError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, viewMilestone(m, time.Now()))
}

func (h *Handler) updateMilestone(w http.ResponseWriter, r *http.Request) {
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
	mid, ok := productionID(w, r, "milestoneId")
	if !ok {
		return
	}
	var input milestoneUpdateInput
	if !readMilestoneJSON(w, r, &input) {
		return
	}
	if input.Stage == nil && input.TargetDate == nil && input.Status == nil && input.Evidence == nil {
		writeError(w, http.StatusBadRequest, "at least one milestone field is required")
		return
	}
	var m models.Milestone
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		order, err := lockProductionOrder(tx, user, id)
		if err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND order_id = ?", mid, id).First(&m).Error; err != nil {
			return err
		}
		before := m
		if input.Stage != nil {
			m.Stage = *input.Stage
		}
		if input.TargetDate != nil {
			m.TargetDate = input.TargetDate.UTC()
		}
		if input.Evidence != nil {
			m.Evidence = *input.Evidence
		}
		if input.Status != nil {
			m.Status = *input.Status
		}
		if err := services.ValidateMilestoneFields(&m); err != nil {
			return err
		}
		if err := services.ValidateMilestoneTransition(before.Status, m.Status); err != nil {
			return err
		}
		if before.Status == services.MilestoneDone && (m.Stage != before.Stage || !m.TargetDate.Equal(before.TargetDate)) {
			return services.ErrMilestoneTransition
		}
		if m.Status != before.Status {
			if order.SampleRequired || m.RequiresSampleApproval {
				sample, err := latestOrderSample(tx, id)
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return services.ErrMilestoneSample
				}
				if err != nil {
					return err
				}
				if sample.Status != "approved" {
					return services.ErrMilestoneSample
				}
			}
			now := time.Now().UTC()
			m.ActualDate = &now
		}
		return tx.Model(&m).Updates(map[string]any{"stage": m.Stage, "target_date": m.TargetDate, "status": m.Status, "evidence": m.Evidence, "actual_date": m.ActualDate}).Error
	})
	if err != nil {
		writeMilestoneError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, viewMilestone(m, time.Now()))
}

func writeMilestoneError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, http.StatusNotFound, "order or milestone not found")
	case errors.Is(err, services.ErrMilestoneInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrMilestoneTransition), errors.Is(err, services.ErrProductionOrder), errors.Is(err, services.ErrMilestoneSample):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "could not manage production milestones")
	}
}
