package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"factorymatch/internal/auth"
	"factorymatch/internal/config"
	"factorymatch/internal/models"
	"factorymatch/internal/services"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestSupplierAwardAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	create := func(v any) {
		t.Helper()
		if err := tx.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	suffix := fmt.Sprint(time.Now().UnixNano())
	user := func(name string, role models.Role) models.User {
		u := models.User{Name: name, Email: name + suffix + "@example.invalid", Role: role, Status: models.StatusActive}
		create(&u)
		return u
	}
	buyer, other := user("buyer", models.RoleBuyer), user("other", models.RoleBuyer)
	winner, loser, outsider := user("winner", models.RoleManufacturer), user("loser", models.RoleManufacturer), user("outsider", models.RoleManufacturer)
	ws1 := models.Workshop{UserID: winner.ID, Name: "Winner", Verified: true, VerificationStatus: "approved"}
	create(&ws1)
	ws2 := models.Workshop{UserID: loser.ID, Name: "Loser", Verified: true, VerificationStatus: "approved"}
	create(&ws2)
	now := time.Now()
	rfq := models.RFQ{BuyerID: buyer.ID, Title: "Award test", Process: "CNC machining", Material: "Aluminium", Quantity: 10, Dimensions: "100 x 50 x 10 mm", Tolerances: "+/- 0.1 mm", SpecialInstructions: "Deburr edges", DeliveryLocation: "Dhaka", Status: models.RFQClosed, Deadline: now.Add(-time.Hour)}
	create(&rfq)
	for _, drawing := range []models.RFQDrawing{
		{RFQID: rfq.ID, DrawingKey: "bracket", Name: "Bracket", Revision: 1, UploadedByID: buyer.ID},
		{RFQID: rfq.ID, DrawingKey: "bracket", Name: "Bracket", Revision: 2, UploadedByID: buyer.ID},
		{RFQID: rfq.ID, DrawingKey: "cover", Name: "Cover", Revision: 1, UploadedByID: buyer.ID},
	} {
		d := drawing
		create(&d)
	}
	draft := models.RFQ{BuyerID: buyer.ID, Title: "Draft test", Status: models.RFQDraft, Deadline: now.Add(time.Hour)}
	create(&draft)
	quote := func(r models.RFQ, ws models.Workshop, version int, valid time.Time, withdrawn bool) models.Quotation {
		q := models.Quotation{RFQID: r.ID, WorkshopID: ws.ID, Version: version, Quantity: 10, PriceBDT: 1000, LeadTimeDays: 3, ValidUntil: valid, Conditions: "Deliver during working hours", Withdrawn: withdrawn}
		create(&q)
		return q
	}
	old := quote(rfq, ws1, 1, now.Add(time.Hour), false)
	chosen := quote(rfq, ws1, 2, now.Add(time.Hour), false)
	expired := quote(rfq, ws2, 1, now.Add(-time.Hour), false)
	withdrawn := quote(rfq, ws2, 2, now.Add(time.Hour), true)
	alternative := quote(rfq, ws2, 3, now.Add(time.Hour), false)
	draftQuote := quote(draft, ws1, 1, now.Add(time.Hour), false)
	// Separate RFQs for expired and withdrawn latest-version cases.
	expiredRFQ := models.RFQ{BuyerID: buyer.ID, Status: models.RFQOpen, Deadline: now.Add(time.Hour)}
	create(&expiredRFQ)
	expiredLatest := quote(expiredRFQ, ws1, 1, now.Add(-time.Hour), false)
	withdrawnRFQ := models.RFQ{BuyerID: buyer.ID, Status: models.RFQOpen, Deadline: now.Add(time.Hour)}
	create(&withdrawnRFQ)
	withdrawnLatest := quote(withdrawnRFQ, ws1, 1, now.Add(time.Hour), true)
	secret := "award-test-secret"
	mux := http.NewServeMux()
	mailer := &recordingAwardMailer{}
	(&Handler{DB: tx, JWTSecret: secret, AwardMailer: mailer}).registerRoutes(mux, config.Config{JWTSecret: secret})
	requestPath := func(method, path string, u models.User, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if u.ID != 0 {
			token, err := auth.Issue(u.ID, string(u.Role), u.TokenVersion, secret)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s: want %d got %d: %s", method, want, w.Code, w.Body.String())
		}
		return w
	}
	request := func(method string, r models.RFQ, u models.User, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		return requestPath(method, fmt.Sprintf("/api/rfqs/%d/award", r.ID), u, body, want)
	}
	post := func(r models.RFQ, u models.User, q models.Quotation, want int) *httptest.ResponseRecorder {
		return request("POST", r, u, fmt.Sprintf(`{"quotation_id":%d}`, q.ID), want)
	}
	post(rfq, models.User{}, chosen, 401)
	post(rfq, other, chosen, 404)
	post(rfq, winner, chosen, 403)
	request("POST", rfq, buyer, `{}`, 400)
	post(rfq, buyer, draftQuote, 404)
	post(draft, buyer, draftQuote, 409)
	post(rfq, buyer, old, 409)
	post(rfq, buyer, expired, 409)
	post(rfq, buyer, withdrawn, 409)
	post(expiredRFQ, buyer, expiredLatest, 409)
	post(withdrawnRFQ, buyer, withdrawnLatest, 409)
	request("GET", rfq, buyer, "", 404)
	w := post(rfq, buyer, chosen, 201)
	var got awardResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Award == nil || got.Award.QuotationID != chosen.ID || got.Outcome != "awarded" || got.OrderID == 0 {
		t.Fatalf("unexpected award: %s", w.Body.String())
	}
	post(rfq, buyer, chosen, 200)
	post(rfq, buyer, alternative, 409)
	if len(mailer.messages) != 2 || mailer.messages[0].UserID != winner.ID || !mailer.messages[0].Selected || mailer.messages[1].UserID != loser.ID || mailer.messages[1].Selected {
		t.Fatalf("wrong or duplicate email outcomes: %d messages", len(mailer.messages))
	}
	if got.EmailNotifications == nil || got.EmailNotifications.Accepted != 1 || got.EmailNotifications.Failed != 1 {
		t.Fatal("expected partial delivery summary while award still succeeds")
	}

	request("GET", rfq, buyer, "", 200)
	request("GET", rfq, other, "", 404)
	request("GET", rfq, outsider, "", 404)
	w = request("GET", rfq, winner, "", 200)
	if !strings.Contains(w.Body.String(), `"outcome":"selected"`) {
		t.Fatal(w.Body.String())
	}
	w = request("GET", rfq, loser, "", 200)
	if !strings.Contains(w.Body.String(), `"outcome":"not_selected"`) || strings.Contains(w.Body.String(), `"award":`) {
		t.Fatal(w.Body.String())
	}
	var stored models.RFQ
	if err := tx.First(&stored, rfq.ID).Error; err != nil || stored.Status != models.RFQAwarded {
		t.Fatalf("RFQ not awarded: %v %v", stored.Status, err)
	}
	var count int64
	if err := tx.Model(&models.SupplierAward{}).Where("rfq_id = ?", rfq.ID).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("award count %d: %v", count, err)
	}
	if err := tx.Model(&models.ManufacturingOrder{}).Where("rfq_id = ?", rfq.ID).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("order count %d after award replay: %v", count, err)
	}
	var order models.ManufacturingOrder
	if err := tx.First(&order, got.OrderID).Error; err != nil {
		t.Fatal(err)
	}
	if order.BuyerConfirmed || order.WorkshopConfirmed || order.SpecVersion != 2 || order.DeliveryRequirements != "Dhaka" {
		t.Fatalf("unexpected order snapshot fields: %+v", order)
	}
	var snapshot struct {
		Version  int `json:"version"`
		Drawings []struct {
			Key      string `json:"key"`
			Revision int    `json:"revision"`
		} `json:"drawings"`
	}
	if err := json.Unmarshal([]byte(order.SpecificationSnapshot), &snapshot); err != nil || snapshot.Version != 1 || len(snapshot.Drawings) != 2 || snapshot.Drawings[0].Key != "bracket" || snapshot.Drawings[0].Revision != 2 || snapshot.Drawings[1].Key != "cover" {
		t.Fatalf("unexpected specification snapshot: %s (%v)", order.SpecificationSnapshot, err)
	}
	expectedDelivery := got.Award.CreatedAt.AddDate(0, 0, 3)
	if order.AgreedDeliveryDate == nil || order.AgreedDeliveryDate.Sub(expectedDelivery) > time.Millisecond || expectedDelivery.Sub(*order.AgreedDeliveryDate) > time.Millisecond {
		t.Fatalf("agreed delivery date %v, want %v", order.AgreedDeliveryDate, expectedDelivery)
	}
	detailPath := fmt.Sprintf("/api/orders/%d", got.OrderID)
	detail := requestPath("GET", detailPath, buyer, "", 200)
	if !strings.Contains(detail.Body.String(), `"rfq_title":"Award test"`) || !strings.Contains(detail.Body.String(), `"workshop_name":"Winner"`) || !strings.Contains(detail.Body.String(), `"specification_snapshot"`) {
		t.Fatalf("unexpected order detail: %s", detail.Body.String())
	}
	requestPath("GET", detailPath, winner, "", 200)
	requestPath("GET", detailPath, loser, "", 404)
	requestPath("GET", detailPath, other, "", 404)
	confirmPath := fmt.Sprintf("/api/orders/%d/confirm", got.OrderID)
	requestPath("PATCH", confirmPath, loser, "", 404)
	requestPath("PATCH", confirmPath, winner, "", 200)
	if err := tx.First(&order, got.OrderID).Error; err != nil || order.Status != awaitingConfirmation || order.BuyerConfirmed || !order.WorkshopConfirmed {
		t.Fatalf("winner-only confirmation should remain awaiting buyer: %+v (%v)", order, err)
	}
	requestPath("PATCH", confirmPath, buyer, "", 200)
	requestPath("PATCH", confirmPath, winner, "", 200)
	if err := tx.First(&order, got.OrderID).Error; err != nil || order.Status != inProduction || !order.BuyerConfirmed || !order.WorkshopConfirmed {
		t.Fatalf("confirmed manufacturing order not ready: %s %v", order.Status, err)
	}
}

// The fake intentionally fails the losing supplier email; the committed award must survive.
type recordingAwardMailer struct{ messages []services.AwardEmail }

func (m *recordingAwardMailer) SendAward(_ context.Context, email services.AwardEmail) (string, error) {
	m.messages = append(m.messages, email)
	if !email.Selected {
		return "", errors.New("simulated provider failure")
	}
	return "fake-message-id", nil
}

func (m *recordingAwardMailer) SendPasswordReset(_ context.Context, _, _ string) (string, error) {
	return "test", nil
}
