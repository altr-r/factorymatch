package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"factorymatch/internal/models"
	"factorymatch/internal/services"

	"gorm.io/gorm"
)

type dashboardFilter struct {
	From   *time.Time
	Before *time.Time
	Status string
}

type dashboardStatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type dashboardOrderItem struct {
	ID                 uint       `json:"id"`
	RFQID              uint       `json:"rfq_id"`
	RFQTitle           string     `json:"rfq_title"`
	WorkshopName       string     `json:"workshop_name"`
	PriceBDT           int64      `json:"price_bdt"`
	Quantity           int        `json:"quantity"`
	Status             string     `json:"status"`
	AgreedDeliveryDate *time.Time `json:"agreed_delivery_date"`
	CreatedAt          time.Time  `json:"created_at"`
}

type orderDashboardResponse struct {
	Role                models.Role            `json:"role"`
	RFQCount            int64                  `json:"rfq_count"`
	QuotationCount      int64                  `json:"quotation_count"`
	AwardedOrders       int64                  `json:"awarded_orders"`
	OverdueMilestones   int64                  `json:"overdue_milestones"`
	CompletedDeliveries int64                  `json:"completed_deliveries"`
	OrderStatuses       []dashboardStatusCount `json:"order_statuses"`
	MilestoneStatuses   []dashboardStatusCount `json:"milestone_statuses"`
	AvailableStatuses   []string               `json:"available_statuses"`
	Orders              []dashboardOrderItem   `json:"orders"`
	GeneratedAt         time.Time              `json:"generated_at"`
}

// Parse inclusive date filters using Bangladesh calendar dates.
func parseDashboardFilter(r *http.Request) (dashboardFilter, error) {
	query := r.URL.Query()

	filter := dashboardFilter{
		Status: strings.TrimSpace(query.Get("status")),
	}

	location := time.FixedZone("Bangladesh", 6*60*60)

	parseDate := func(value string, name string) (*time.Time, error) {
		if value == "" {
			return nil, nil
		}

		date, err := time.ParseInLocation(
			"2006-01-02", value, location,
		)

		if err != nil || date.Year() < 1 {
			return nil, fmt.Errorf("%s must use YYYY-MM-DD", name)
		}

		return &date, nil
	}

	var err error

	filter.From, err = parseDate(query.Get("from"), "from")
	if err != nil {
		return filter, err
	}

	end, err := parseDate(query.Get("to"), "to")
	if err != nil {
		return filter, err
	}

	if end != nil {
		before := end.AddDate(0, 0, 1)
		filter.Before = &before
	}

	if filter.From != nil && filter.Before != nil &&
		!filter.From.Before(*filter.Before) {
		return filter, fmt.Errorf("from date must not be after to date")
	}

	if len(filter.Status) > 64 {
		return filter, fmt.Errorf("invalid order status")
	}

	return filter, nil
}

// Apply an inclusive start date and exclusive end date.
func dashboardDateRange(
	query *gorm.DB,
	column string,
	filter dashboardFilter,
) *gorm.DB {
	if filter.From != nil {
		query = query.Where(column+" >= ?", *filter.From)
	}

	if filter.Before != nil {
		query = query.Where(column+" < ?", *filter.Before)
	}

	return query
}

// Reuse the existing authorized production-order scope.
func dashboardOrderScope(
	database *gorm.DB,
	user models.User,
	filter dashboardFilter,
) *gorm.DB {
	query := productionOrderScope(database, user)

	query = dashboardDateRange(
		query,
		"manufacturing_orders.created_at",
		filter,
	)

	if filter.Status != "" {
		query = query.Where(
			"manufacturing_orders.status = ?", filter.Status,
		)
	}

	return query
}

// FAC-39: Role-specific dashboard and performance report.
func (h *Handler) getOrderPerformanceDashboard(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !h.requireDB(w) {
		return
	}

	user, ok := productionUser(w, r)
	if !ok {
		return
	}

	filter, err := parseDashboardFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	now := time.Now()

	result := orderDashboardResponse{
		Role:              user.Role,
		OrderStatuses:     []dashboardStatusCount{},
		MilestoneStatuses: []dashboardStatusCount{},
		AvailableStatuses: []string{},
		Orders:            []dashboardOrderItem{},
		GeneratedAt:       now,
	}

	err = h.DB.WithContext(r.Context()).Transaction(
		func(tx *gorm.DB) error {

			// 1. Count RFQs belonging to the authorized user.
			rfqs := tx.Model(&models.RFQ{})

			if user.Role == models.RoleBuyer {
				rfqs = rfqs.Where("rfqs.buyer_id = ?", user.ID)
			} else {
				rfqs = rfqs.Where(`
					EXISTS (
						SELECT 1
						FROM rfq_invitations i
						JOIN workshops w ON w.id = i.workshop_id
						WHERE i.rfq_id = rfqs.id
						AND w.user_id = ?
					)
				`, user.ID)
			}

			rfqs = dashboardDateRange(
				rfqs, "rfqs.created_at", filter,
			)

			if err := rfqs.Count(&result.RFQCount).Error; err != nil {
				return err
			}

			// 2. Count distinct quotation offers.
			// Withdrawal records and repeated revisions
			// do not inflate the number of offers.
			quotations := tx.Model(&models.Quotation{}).
				Where("quotations.withdrawn = ?", false)

			if user.Role == models.RoleBuyer {
				quotations = quotations.Where(`
					EXISTS (
						SELECT 1 FROM rfqs
						WHERE rfqs.id = quotations.rfq_id
						AND rfqs.buyer_id = ?
					)
				`, user.ID)
			} else {
				quotations = quotations.Where(`
					EXISTS (
						SELECT 1 FROM workshops
						WHERE workshops.id = quotations.workshop_id
						AND workshops.user_id = ?
					)
				`, user.ID)
			}

			quotations = dashboardDateRange(
				quotations, "quotations.created_at", filter,
			)

			err := quotations.Select(
				"COUNT(DISTINCT (quotations.rfq_id, quotations.workshop_id))",
			).Row().Scan(&result.QuotationCount)

			if err != nil {
				return err
			}

			// 3. Retrieve available order statuses for filters.
			if err := productionOrderScope(tx, user).
				Distinct("manufacturing_orders.status").
				Order("manufacturing_orders.status ASC").
				Pluck("manufacturing_orders.status",
					&result.AvailableStatuses).Error; err != nil {
				return err
			}

			// 4. Calculate order counts grouped by status.
			if err := dashboardOrderScope(tx, user, filter).
				Select("manufacturing_orders.status, COUNT(*) AS count").
				Group("manufacturing_orders.status").
				Order("manufacturing_orders.status ASC").
				Scan(&result.OrderStatuses).Error; err != nil {
				return err
			}

			for _, status := range result.OrderStatuses {
				result.AwardedOrders += status.Count
			}

			// 5. Calculate effective milestone statuses.
			var milestones []models.Milestone

			orderIDs := dashboardOrderScope(tx, user, filter).
				Select("manufacturing_orders.id")

			if err := tx.Model(&models.Milestone{}).
				Where("order_id IN (?)", orderIDs).
				Select("status, target_date").
				Find(&milestones).Error; err != nil {
				return err
			}

			milestoneCounts := make(map[string]int64)

			for _, milestone := range milestones {
				status := services.EffectiveMilestoneStatus(
					milestone, now,
				)

				milestoneCounts[status]++

				if status == services.MilestoneOverdue {
					result.OverdueMilestones++
				}
			}

			for status, count := range milestoneCounts {
				result.MilestoneStatuses = append(
					result.MilestoneStatuses,
					dashboardStatusCount{
						Status: status,
						Count:  count,
					},
				)
			}

			sort.Slice(result.MilestoneStatuses, func(i, j int) bool {
				return result.MilestoneStatuses[i].Status <
					result.MilestoneStatuses[j].Status
			})

			// 6. Count fully accepted deliveries by distinct order.
			deliveryOrderIDs := dashboardOrderScope(tx, user, filter).
				Select("manufacturing_orders.id")

			if err := tx.Model(&models.Delivery{}).
				Where("order_id IN (?)", deliveryOrderIDs).
				Where("acceptance = ? AND outstanding_qty = ?", "full", 0).
				Distinct("order_id").
				Count(&result.CompletedDeliveries).Error; err != nil {
				return err
			}

			// 7. Return the latest 100 matching orders.
			return dashboardOrderScope(tx, user, filter).
				Joins("LEFT JOIN rfqs ON rfqs.id = manufacturing_orders.rfq_id").
				Joins("LEFT JOIN workshops ON workshops.id = manufacturing_orders.workshop_id").
				Select(`
					manufacturing_orders.id,
					manufacturing_orders.rfq_id,
					COALESCE(rfqs.title, '') AS rfq_title,
					COALESCE(workshops.name, '') AS workshop_name,
					manufacturing_orders.price_bdt,
					manufacturing_orders.quantity,
					manufacturing_orders.status,
					manufacturing_orders.agreed_delivery_date,
					manufacturing_orders.created_at
				`).
				Order("manufacturing_orders.created_at DESC, manufacturing_orders.id DESC").
				Limit(100).
				Scan(&result.Orders).Error
		},
		&sql.TxOptions{
			Isolation: sql.LevelRepeatableRead,
			ReadOnly:  true,
		},
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError,
			"could not generate order dashboard")
		return
	}

	writeJSON(w, http.StatusOK, result)
}
