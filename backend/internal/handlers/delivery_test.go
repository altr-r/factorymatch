package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"factorymatch/internal/auth"
	"factorymatch/internal/config"
	"factorymatch/internal/db"
	"factorymatch/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestDeliveryAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := db.Migrate(database); err != nil {
		t.Fatal(err)
	}
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	save := func(value any) {
		t.Helper()
		if err := tx.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	suffix := fmt.Sprint(time.Now().UnixNano())
	buyer := models.User{Name: "Buyer", Email: "buyer" + suffix + "@example.invalid", Role: models.RoleBuyer, Status: models.StatusActive}
	manufacturer := models.User{Name: "Manufacturer", Email: "manufacturer" + suffix + "@example.invalid", Role: models.RoleManufacturer, Status: models.StatusActive}
	outsider := models.User{Name: "Outsider", Email: "outsider" + suffix + "@example.invalid", Role: models.RoleManufacturer, Status: models.StatusActive}
	save(&buyer)
	save(&manufacturer)
	save(&outsider)
	save(&models.OrganizationProfile{UserID: buyer.ID, BusinessName: "Buyer Ltd", ContactPerson: "Buyer Person", ContactDetails: "01712345678", District: "Dhaka", Description: "Test"})
	workshop := models.Workshop{UserID: manufacturer.ID, Name: "Delivery Test", Address: "Dhaka", Verified: true, VerificationStatus: "approved"}
	save(&workshop)
	order := models.ManufacturingOrder{
		BuyerID:              buyer.ID,
		WorkshopID:           workshop.ID,
		Quantity:             10,
		DeliveryRequirements: "Dhaka",
		BuyerConfirmed:       true,
		WorkshopConfirmed:    true,
		Status:               "in-production",
	}
	save(&order)

	const secret = "delivery-api-fixture-secret"
	mux := http.NewServeMux()
	RegisterRoutes(mux, tx, config.Config{JWTSecret: secret, FrontendOrigin: "http://localhost:5173"})
	request := func(method, path string, user models.User, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if user.ID != 0 {
			token, err := auth.Issue(user.ID, string(user.Role), user.TokenVersion, secret)
			if err != nil {
				t.Fatal(err)
			}
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	path := fmt.Sprintf("/api/orders/%d/deliveries", order.ID)

	request("GET", path, models.User{}, "", http.StatusUnauthorized)
	request("POST", path, buyer, `{"dispatch_date":"2026-12-24T00:00:00Z","delivered_quantity":3,"delivery_reference":"REF-1"}`, http.StatusForbidden)
	request("POST", path, outsider, `{"dispatch_date":"2026-12-24T00:00:00Z","delivered_quantity":3,"delivery_reference":"REF-1"}`, http.StatusNotFound)
	request("POST", path, manufacturer, `{"dispatch_date":"2026-12-24T00:00:00Z","delivered_quantity":3,"delivery_reference":"REF-1"}`, http.StatusServiceUnavailable)

	var delivery models.Delivery
	if err := tx.Where("order_id = ?", order.ID).First(&delivery).Error; err != nil {
		t.Fatal(err)
	}
	if delivery.DeliveredQty != 3 || delivery.Reference != "REF-1" || delivery.Invoice == "" {
		t.Fatalf("bad persisted delivery: %+v", delivery)
	}

	request("POST", path, manufacturer, `{"dispatch_date":"2026-12-24T00:00:00Z","delivered_quantity":8,"delivery_reference":"REF-2"}`, http.StatusConflict)

	acceptPath := fmt.Sprintf("%s/%d/accept", path, delivery.ID)
	request("POST", acceptPath, manufacturer, `{"acceptance":"partial","accepted_quantity":2}`, http.StatusForbidden)
	request("POST", acceptPath, buyer, `{"acceptance":"partial","accepted_quantity":2}`, http.StatusOK)
	request("POST", acceptPath, buyer, `{"acceptance":"full"}`, http.StatusOK)

	var history []models.DeliveryAcceptance
	if err := tx.Where("delivery_id = ?", delivery.ID).Order("id ASC").Find(&history).Error; err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].AcceptedQty != 2 || history[1].AcceptedQty != 1 {
		t.Fatalf("bad acceptance history: %+v", history)
	}

	var updated models.Delivery
	if err := tx.First(&updated, delivery.ID).Error; err != nil {
		t.Fatal(err)
	}
	var accepted int64
	if err := tx.Model(&models.DeliveryAcceptance{}).Where("order_id = ?", order.ID).Select("COALESCE(SUM(accepted_qty),0)").Scan(&accepted).Error; err != nil {
		t.Fatal(err)
	}
	if updated.AcceptedQty != 3 || updated.OutstandingQty != 7 || accepted != 3 {
		t.Fatalf("bad quantities: delivery=%+v accepted=%d", updated, accepted)
	}

	request("POST", acceptPath, buyer, `{"acceptance":"issue","issue_notes":"Damaged packaging"}`, http.StatusOK)
	var issue models.DeliveryAcceptance
	if err := tx.Where("delivery_id = ? AND acceptance = ?", delivery.ID, "issue").First(&issue).Error; err != nil {
		t.Fatal(err)
	}
	if issue.IssueNotes != "Damaged packaging" {
		t.Fatalf("bad issue: %+v", issue)
	}

	var list deliverySummary
	w := request("GET", path, buyer, "", http.StatusOK)
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if list.OrderedQty != 10 || list.DeliveredQty != 3 || list.AcceptedQty != 3 || list.OutstandingQty != 7 {
		t.Fatalf("bad summary: %+v", list)
	}
}
