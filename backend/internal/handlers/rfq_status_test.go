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
	"factorymatch/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRFQStatusPreflight(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, nil, config.Config{FrontendOrigin: "http://localhost:5173"})
	req := httptest.NewRequest(http.MethodOptions, "/api/rfqs/1/close", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "PATCH")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent || !strings.Contains(w.Header().Get("Access-Control-Allow-Methods"), "PATCH") {
		t.Fatalf("preflight: %d %v", w.Code, w.Header())
	}
}

func TestRFQStatusAPI(t *testing.T) {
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
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	suffix := fmt.Sprint(time.Now().UnixNano())
	makeUser := func(name string, role models.Role, status models.AccountStatus) models.User {
		u := models.User{Name: name, Email: name + suffix + "@example.invalid", Role: role, Status: status}
		if err := tx.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
		return u
	}
	owner := makeUser("owner", models.RoleBuyer, models.StatusActive)
	other := makeUser("other", models.RoleBuyer, models.StatusActive)
	manufacturer := makeUser("manufacturer", models.RoleManufacturer, models.StatusActive)
	suspended := makeUser("suspended", models.RoleBuyer, models.StatusSuspended)
	makeRFQ := func(status models.RFQStatus, deadline time.Time) models.RFQ {
		rfq := models.RFQ{BuyerID: owner.ID, Title: "Status test", Status: status, Deadline: deadline}
		if err := tx.Create(&rfq).Error; err != nil {
			t.Fatal(err)
		}
		return rfq
	}
	future := time.Now().Add(time.Hour)
	open := makeRFQ(models.RFQOpen, future)
	draft := makeRFQ(models.RFQDraft, future)
	awarded := makeRFQ(models.RFQAwarded, future)
	expired := makeRFQ(models.RFQOpen, time.Now().Add(-time.Hour))
	workshop := models.Workshop{UserID: manufacturer.ID, Name: "RFQ test workshop", Verified: true}
	if err := tx.Create(&workshop).Error; err != nil {
		t.Fatal(err)
	}
	quote := models.Quotation{RFQID: open.ID, WorkshopID: workshop.ID, Quantity: 10, PriceBDT: 5000, Version: 1, ValidUntil: future}
	if err := tx.Create(&quote).Error; err != nil {
		t.Fatal(err)
	}
	secret := "rfq-status-test-secret"
	mux := http.NewServeMux()
	RegisterRoutes(mux, tx, config.Config{JWTSecret: secret, FrontendOrigin: "http://localhost:5173"})
	request := func(method, path string, user models.User, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		if user.ID != 0 {
			token, err := auth.Issue(user.ID, string(user.Role), secret)
			if err != nil {
				t.Fatal(err)
			}
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: want %d; got %d %s", method, path, want, w.Code, w.Body.String())
		}
		return w
	}
	path := func(rfq models.RFQ, action string) string { return fmt.Sprintf("/api/rfqs/%d/%s", rfq.ID, action) }
	assertStatus := func(w *httptest.ResponseRecorder, status models.RFQStatus, accept bool, passed bool) {
		t.Helper()
		var got rfqStatusResponse
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Status != status || got.AcceptingQuotations != accept || got.DeadlinePassed != passed {
			t.Fatalf("unexpected status response: %+v", got)
		}
	}
	assertStatus(request("GET", path(open, "status"), owner, 200), models.RFQOpen, true, false)
	assertStatus(request("GET", path(expired, "status"), owner, 200), models.RFQOpen, false, true)
	request("GET", path(open, "status"), other, 404)
	request("PATCH", path(open, "close"), other, 404)
	request("PATCH", path(open, "close"), manufacturer, 403)
	request("PATCH", path(open, "close"), suspended, 403)
	request("PATCH", path(open, "close"), models.User{}, 401)
	request("PATCH", "/api/rfqs/abc/close", owner, 400)
	request("PATCH", path(draft, "close"), owner, 409)
	request("PATCH", path(awarded, "cancel"), owner, 409)
	assertStatus(request("PATCH", path(open, "close"), owner, 200), models.RFQClosed, false, false)
	assertStatus(request("PATCH", path(open, "close"), owner, 200), models.RFQClosed, false, false)
	assertStatus(request("PATCH", path(open, "cancel"), owner, 200), models.RFQCancelled, false, false)
	request("PATCH", path(open, "close"), owner, 409)
	assertStatus(request("PATCH", path(draft, "cancel"), owner, 200), models.RFQCancelled, false, false)
	var savedQuote models.Quotation
	if err := tx.First(&savedQuote, quote.ID).Error; err != nil || savedQuote.RFQID != open.ID || savedQuote.PriceBDT != quote.PriceBDT {
		t.Fatalf("quotation history not preserved: %+v %v", savedQuote, err)
	}
	var saved models.RFQ
	if err := tx.First(&saved, open.ID).Error; err != nil || saved.Status != models.RFQCancelled {
		t.Fatalf("history not preserved: %+v %v", saved, err)
	}
}
