package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"factorymatch/internal/models"
	"factorymatch/internal/steadfast"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type deliveryCreateInput struct {
	DispatchDate      time.Time `json:"dispatch_date"`
	DeliveredQty      int       `json:"delivered_quantity"`
	DeliveryReference string    `json:"delivery_reference"`
}

type deliveryAcceptanceInput struct {
	Acceptance  string `json:"acceptance"`
	AcceptedQty int    `json:"accepted_quantity"`
	IssueNotes  string `json:"issue_notes"`
}

type deliveryView struct {
	models.Delivery
	Acceptances []models.DeliveryAcceptance `json:"acceptance_history"`
}

type deliverySummary struct {
	OrderedQty     int            `json:"ordered_quantity"`
	DeliveredQty   int            `json:"delivered_quantity"`
	AcceptedQty    int            `json:"accepted_quantity"`
	OutstandingQty int            `json:"outstanding_quantity"`
	Deliveries     []deliveryView `json:"deliveries"`
}

func readDeliveryJSON(w http.ResponseWriter, r *http.Request, out any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		writeError(w, http.StatusBadRequest, "invalid delivery JSON")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid delivery JSON")
		return false
	}
	return true
}

func sumDeliveredQty(tx *gorm.DB, orderID uint) (int, error) {
	var sum int64
	err := tx.Model(&models.Delivery{}).
		Where("order_id = ?", orderID).
		Where("booking_state <> ?", "failed").
		Select("COALESCE(SUM(delivered_qty), 0)").Scan(&sum).Error
	return int(sum), err
}

func sumAcceptedQty(tx *gorm.DB, orderID uint) (int, error) {
	var sum int64
	err := tx.Model(&models.DeliveryAcceptance{}).Where("order_id = ?", orderID).Select("COALESCE(SUM(accepted_qty), 0)").Scan(&sum).Error
	return int(sum), err
}

func (h *Handler) listOrderDeliveries(w http.ResponseWriter, r *http.Request) {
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
		writeDeliveryError(w, err)
		return
	}
	delivered, err := sumDeliveredQty(database, id)
	if err != nil {
		writeDeliveryError(w, err)
		return
	}
	accepted, err := sumAcceptedQty(database, id)
	if err != nil {
		writeDeliveryError(w, err)
		return
	}
	outstanding := order.Quantity - accepted
	if outstanding < 0 {
		outstanding = 0
	}
	var rows []models.Delivery
	if err := database.Where("order_id = ?", id).Order("created_at ASC, id ASC").Find(&rows).Error; err != nil {
		writeDeliveryError(w, err)
		return
	}
	deliveries := make([]deliveryView, 0, len(rows))
	for _, row := range rows {
		var history []models.DeliveryAcceptance
		if err := database.Where("delivery_id = ?", row.ID).Order("created_at ASC, id ASC").Find(&history).Error; err != nil {
			writeDeliveryError(w, err)
			return
		}
		deliveries = append(deliveries, deliveryView{Delivery: row, Acceptances: history})
	}
	writeJSON(w, http.StatusOK, deliverySummary{
		OrderedQty:     order.Quantity,
		DeliveredQty:   delivered,
		AcceptedQty:    accepted,
		OutstandingQty: outstanding,
		Deliveries:     deliveries,
	})
}

func (h *Handler) createOrderDelivery(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := productionUser(w, r)
	if !ok {
		return
	}
	if user.Role != models.RoleManufacturer {
		writeError(w, http.StatusForbidden, "only manufacturers can create deliveries")
		return
	}
	id, ok := productionID(w, r, "id")
	if !ok {
		return
	}
	var input deliveryCreateInput
	if !readDeliveryJSON(w, r, &input) {
		return
	}
	input.DeliveryReference = strings.TrimSpace(input.DeliveryReference)
	if input.DispatchDate.IsZero() || input.DeliveredQty <= 0 || input.DeliveryReference == "" {
		writeError(w, http.StatusBadRequest, "dispatch date, delivered quantity and delivery reference are required")
		return
	}
	if len(input.DeliveryReference) > 255 {
		writeError(w, http.StatusBadRequest, "delivery reference must be at most 255 characters")
		return
	}

	var delivery models.Delivery
	var providerErr error
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var order models.ManufacturingOrder
		if err := productionOrderScope(tx, user).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("manufacturing_orders.id = ?", id).First(&order).Error; err != nil {
			return err
		}
		if !order.BuyerConfirmed || !order.WorkshopConfirmed || order.Status != "in-production" {
			return errDeliveryOrderState
		}
		delivered, err := sumDeliveredQty(tx, id)
		if err != nil {
			return err
		}
		if delivered+input.DeliveredQty > order.Quantity {
			return errDeliveryQuantity
		}

		var existing models.Delivery
		err = tx.Where("order_id = ? AND dispatch_date = ? AND delivered_qty = ? AND reference = ?",
			id, input.DispatchDate.UTC(), input.DeliveredQty, input.DeliveryReference).
			First(&existing).Error
		if err == nil {
			delivery = existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		var buyer models.User
		if err := tx.First(&buyer, order.BuyerID).Error; err != nil {
			return err
		}
		var profile models.OrganizationProfile
		recipientName := buyer.Name
		recipientPhone := ""
		if err := tx.Where("user_id = ?", buyer.ID).First(&profile).Error; err == nil {
			if strings.TrimSpace(profile.ContactPerson) != "" {
				recipientName = profile.ContactPerson
			}
			recipientPhone = profile.ContactDetails
		}
		recipientAddress := strings.TrimSpace(order.DeliveryRequirements)
		if recipientAddress == "" {
			recipientAddress = "Delivery address not recorded"
		}

		delivery = models.Delivery{
			OrderID:          id,
			CreatedByID:      user.ID,
			DispatchDate:     input.DispatchDate.UTC(),
			DeliveredQty:     input.DeliveredQty,
			Reference:        input.DeliveryReference,
			OutstandingQty:   order.Quantity - delivered - input.DeliveredQty,
			BookingState:     "pending",
			RecipientName:    truncate(recipientName, 100),
			RecipientPhone:   truncate(recipientPhone, 40),
			RecipientAddress: truncate(recipientAddress, 490),
		}
		if delivery.OutstandingQty < 0 {
			delivery.OutstandingQty = 0
		}
		if err := tx.Create(&delivery).Error; err != nil {
			return err
		}
		delivery.Invoice = "FM-O" + strconv.FormatUint(uint64(order.ID), 10) + "-D" + strconv.FormatUint(uint64(delivery.ID), 10)
		delivery.BookingState = "pending"
		if err := tx.Model(&delivery).Updates(map[string]any{"invoice": delivery.Invoice, "booking_state": delivery.BookingState}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		writeDeliveryError(w, err)
		return
	}

	if h.steadfast == nil || !h.steadfast.Configured() {
		writeError(w, http.StatusServiceUnavailable, "Steadfast integration is not configured")
		return
	}
	if delivery.BookingState == "booked" {
		writeJSON(w, http.StatusCreated, deliveryView{Delivery: delivery, Acceptances: []models.DeliveryAcceptance{}})
		return
	}
	if !validSteadfastPhone(delivery.RecipientPhone) {
		_ = h.DB.Model(&models.Delivery{}).Where("id = ?", delivery.ID).Update("booking_state", "failed").Error
		writeError(w, http.StatusBadRequest, "a valid 11-digit Bangladeshi recipient phone number is required")
		return
	}

	result, providerErr := h.steadfast.CreateOrder(r.Context(), steadfast.CreateOrderRequest{
		Invoice:          delivery.Invoice,
		RecipientName:    delivery.RecipientName,
		RecipientPhone:   delivery.RecipientPhone,
		RecipientAddress: delivery.RecipientAddress,
		CODAmount:        0,
		Note:             "FactoryMatch manufacturing order #" + strconv.FormatUint(uint64(delivery.OrderID), 10),
	})
	if providerErr != nil {
		_ = h.DB.Model(&models.Delivery{}).Where("id = ?", delivery.ID).Update("booking_state", "failed").Error
		var apiErr *steadfast.APIError
		if errors.As(providerErr, &apiErr) {
			switch apiErr.StatusCode {
			case http.StatusUnauthorized:
				writeError(w, http.StatusBadGateway, "Steadfast authentication failed: verify the server API key and secret")
			case http.StatusTooManyRequests:
				writeError(w, http.StatusBadGateway, "Steadfast is rate-limited; try again later")
			case http.StatusUnprocessableEntity, http.StatusBadRequest:
				writeError(w, http.StatusBadGateway, "Steadfast rejected the shipment fields")
			default:
				writeError(w, http.StatusBadGateway, "Steadfast shipment could not be created")
			}
			return
		}
		writeError(w, http.StatusBadGateway, "Steadfast shipment could not be created")
		return
	}
	updates := map[string]any{
		"booking_state":    "booked",
		"courier_status":   strings.TrimSpace(result.Status),
		"tracking_code":    strings.TrimSpace(result.TrackingCode),
		"tracking_message": strings.TrimSpace(result.RawMessage),
	}
	if result.ConsignmentID != nil {
		updates["consignment_id"] = *result.ConsignmentID
	}
	if err := h.DB.Model(&delivery).Updates(updates).Error; err != nil {
		writeDeliveryError(w, err)
		return
	}
	delivery.BookingState = "booked"
	delivery.ConsignmentID = result.ConsignmentID
	delivery.TrackingCode = strings.TrimSpace(result.TrackingCode)
	delivery.CourierStatus = strings.TrimSpace(result.Status)
	delivery.TrackingMessage = strings.TrimSpace(result.RawMessage)
	writeJSON(w, http.StatusCreated, deliveryView{Delivery: delivery, Acceptances: []models.DeliveryAcceptance{}})
}

func (h *Handler) refreshOrderDelivery(w http.ResponseWriter, r *http.Request) {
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
	deliveryID, ok := productionID(w, r, "deliveryId")
	if !ok {
		return
	}
	database := h.DB.WithContext(r.Context())
	var order models.ManufacturingOrder
	if err := productionOrderScope(database, user).Where("manufacturing_orders.id = ?", id).First(&order).Error; err != nil {
		writeDeliveryError(w, err)
		return
	}
	var delivery models.Delivery
	if err := database.Where("id = ? AND order_id = ?", deliveryID, id).First(&delivery).Error; err != nil {
		writeDeliveryError(w, err)
		return
	}
	if h.steadfast == nil || !h.steadfast.Configured() {
		writeError(w, http.StatusServiceUnavailable, "Steadfast integration is not configured")
		return
	}
	status, err := h.steadfast.StatusByInvoice(r.Context(), delivery.Invoice)
	if err != nil {
		var apiErr *steadfast.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized {
			writeError(w, http.StatusBadGateway, "Steadfast authentication failed: verify the server API key and secret")
			return
		}
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests {
			writeError(w, http.StatusBadGateway, "Steadfast is rate-limited; try again later")
			return
		}
		writeError(w, http.StatusBadGateway, "could not retrieve Steadfast tracking status")
		return
	}
	now := time.Now().UTC()
	if status.UpdatedAt != nil {
		now = status.UpdatedAt.UTC()
	}
	updates := map[string]any{
		"courier_status":     status.Status,
		"tracking_code":      status.TrackingCode,
		"tracking_message":   status.TrackingMessage,
		"courier_updated_at": now,
	}
	if status.ConsignmentID != nil {
		updates["consignment_id"] = *status.ConsignmentID
	}
	if err := database.Model(&delivery).Updates(updates).Error; err != nil {
		writeDeliveryError(w, err)
		return
	}
	delivery.CourierStatus = status.Status
	delivery.TrackingCode = status.TrackingCode
	delivery.TrackingMessage = status.TrackingMessage
	delivery.CourierUpdatedAt = &now
	delivery.ConsignmentID = status.ConsignmentID
	writeJSON(w, http.StatusOK, deliveryView{Delivery: delivery, Acceptances: []models.DeliveryAcceptance{}})
}

func (h *Handler) acceptOrderDelivery(w http.ResponseWriter, r *http.Request) {
	if !h.requireDB(w) {
		return
	}
	user, ok := productionUser(w, r)
	if !ok {
		return
	}
	if user.Role != models.RoleBuyer {
		writeError(w, http.StatusForbidden, "only buyers can accept deliveries")
		return
	}
	id, ok := productionID(w, r, "id")
	if !ok {
		return
	}
	deliveryID, ok := productionID(w, r, "deliveryId")
	if !ok {
		return
	}
	var input deliveryAcceptanceInput
	if !readDeliveryJSON(w, r, &input) {
		return
	}
	input.Acceptance = strings.TrimSpace(strings.ToLower(input.Acceptance))
	input.IssueNotes = strings.TrimSpace(input.IssueNotes)
	if input.Acceptance != "full" && input.Acceptance != "partial" && input.Acceptance != "issue" {
		writeError(w, http.StatusBadRequest, "acceptance must be full, partial or issue")
		return
	}
	if input.Acceptance == "issue" && input.IssueNotes == "" {
		writeError(w, http.StatusBadRequest, "issue notes are required")
		return
	}

	var delivery models.Delivery
	err := h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var order models.ManufacturingOrder
		if err := productionOrderScope(tx, user).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("manufacturing_orders.id = ?", id).First(&order).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND order_id = ?", deliveryID, id).First(&delivery).Error; err != nil {
			return err
		}
		acceptedForDelivery, err := sumAcceptedForDelivery(tx, delivery.ID)
		if err != nil {
			return err
		}
		remainingForDelivery := delivery.DeliveredQty - acceptedForDelivery
		if remainingForDelivery < 0 {
			remainingForDelivery = 0
		}
		totalAccepted, err := sumAcceptedQty(tx, id)
		if err != nil {
			return err
		}
		outstanding := order.Quantity - totalAccepted
		if outstanding < 0 {
			outstanding = 0
		}
		var acceptedNow int
		switch input.Acceptance {
		case "full":
			acceptedNow = remainingForDelivery
			if acceptedNow <= 0 {
				return errDeliveryAlreadyAccepted
			}
		case "partial":
			acceptedNow = input.AcceptedQty
			if acceptedNow <= 0 || acceptedNow > remainingForDelivery {
				return errDeliveryQuantity
			}
		case "issue":
			acceptedNow = 0
		}
		if acceptedNow > outstanding {
			return errDeliveryQuantity
		}
		if err := tx.Create(&models.DeliveryAcceptance{
			DeliveryID:  delivery.ID,
			OrderID:     id,
			BuyerID:     user.ID,
			Acceptance:  input.Acceptance,
			AcceptedQty: acceptedNow,
			IssueNotes:  input.IssueNotes,
		}).Error; err != nil {
			return err
		}
		totalAccepted += acceptedNow
		outstanding = order.Quantity - totalAccepted
		if outstanding < 0 {
			outstanding = 0
		}
		delivery.AcceptedQty = acceptedForDelivery + acceptedNow
		delivery.OutstandingQty = outstanding
		delivery.Acceptance = input.Acceptance
		delivery.IssueNotes = input.IssueNotes
		now := time.Now().UTC()
		delivery.AcceptedAt = &now
		if input.Acceptance == "issue" {
			delivery.Acceptance = "issue"
		} else if delivery.AcceptedQty >= delivery.DeliveredQty {
			delivery.Acceptance = "full"
		}
		if err := tx.Model(&delivery).Updates(map[string]any{
			"accepted_qty":    delivery.AcceptedQty,
			"outstanding_qty": outstanding,
			"acceptance":      delivery.Acceptance,
			"issue_notes":     delivery.IssueNotes,
			"accepted_at":     delivery.AcceptedAt,
		}).Error; err != nil {
			return err
		}
		if outstanding == 0 {
			order.Status = "delivered"
			if err := tx.Model(&order).Update("status", "delivered").Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		writeDeliveryError(w, err)
		return
	}
	var history []models.DeliveryAcceptance
	if err := h.DB.Where("delivery_id = ?", delivery.ID).Order("created_at ASC, id ASC").Find(&history).Error; err != nil {
		writeDeliveryError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, deliveryView{Delivery: delivery, Acceptances: history})
}

func sumAcceptedForDelivery(tx *gorm.DB, deliveryID uint) (int, error) {
	var sum int64
	err := tx.Model(&models.DeliveryAcceptance{}).Where("delivery_id = ?", deliveryID).Select("COALESCE(SUM(accepted_qty), 0)").Scan(&sum).Error
	return int(sum), err
}

var (
	errDeliveryQuantity        = errors.New("delivery quantity exceeds the valid order quantity")
	errDeliveryAlreadyAccepted = errors.New("this delivery is already fully accepted")
	errDeliveryOrderState      = errors.New("delivery is only allowed for in-production orders confirmed by both parties")
)

func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	return value[:max]
}

func validSteadfastPhone(value string) bool {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.TrimSpace(value))
	return len(digits) == 11 && strings.HasPrefix(digits, "01")
}

func writeDeliveryError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeError(w, http.StatusNotFound, "order or delivery not found")
	case errors.Is(err, errDeliveryQuantity):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, errDeliveryAlreadyAccepted):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, errDeliveryOrderState):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "could not manage delivery")
	}
}

func (h *Handler) steadfastWebhook(w http.ResponseWriter, r *http.Request) {
	if h.SteadfastWebhookToken == "" {
		writeError(w, http.StatusServiceUnavailable, "Steadfast webhook is not configured")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid webhook body")
		return
	}
	given := strings.TrimSpace(r.Header.Get("X-Signature"))
	mac := hmac.New(sha256.New, []byte(h.SteadfastWebhookToken))
	_, _ = mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	if given == "" || len(given) != len(expected) || !hmac.Equal([]byte(given), []byte(expected)) {
		writeError(w, http.StatusUnauthorized, "invalid webhook signature")
		return
	}
	var event struct {
		NotificationType string          `json:"notification_type"`
		ConsignmentID    json.RawMessage `json:"consignment_id"`
		Invoice          string          `json:"invoice"`
		Status           string          `json:"status"`
		TrackingMessage  string          `json:"tracking_message"`
		UpdatedAt        string          `json:"updated_at"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		writeError(w, http.StatusBadRequest, "invalid webhook JSON")
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" {
		sum := sha256.Sum256(body)
		key = "body:" + hex.EncodeToString(sum[:])
	}
	if event.NotificationType != "delivery_status" {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ignored"})
		return
	}
	err = h.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var seen models.DeliveryWebhookEvent
		if err := tx.Where("idempotency_key = ?", key).First(&seen).Error; err == nil {
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var delivery models.Delivery
		query := tx.Where("invoice = ?", strings.TrimSpace(event.Invoice))
		if len(event.ConsignmentID) > 0 && string(event.ConsignmentID) != "null" {
			var id uint64
			if err := json.Unmarshal(event.ConsignmentID, &id); err == nil {
				query = tx.Where("consignment_id = ? OR invoice = ?", id, strings.TrimSpace(event.Invoice))
			}
		}
		if err := query.First(&delivery).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return tx.Create(&models.DeliveryWebhookEvent{
					IdempotencyKey: key,
					EventType:      event.NotificationType,
					Payload:        string(body),
				}).Error
			}
			return err
		}
		now := time.Now().UTC()
		if parsed, err := time.Parse("2006-01-02 15:04:05", strings.TrimSpace(event.UpdatedAt)); err == nil {
			now = parsed
		}
		updates := map[string]any{
			"courier_status":     strings.TrimSpace(event.Status),
			"tracking_message":   strings.TrimSpace(event.TrackingMessage),
			"courier_updated_at": now,
		}
		if err := tx.Model(&delivery).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Create(&models.DeliveryWebhookEvent{
			IdempotencyKey: key,
			EventType:      event.NotificationType,
			Payload:        string(body),
		}).Error
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not process webhook")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "success"})
}
