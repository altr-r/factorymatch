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
	"factorymatch/internal/testsupport"
)

func TestInvitationQuotationVersionAndWindow(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	database, err := testsupport.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	connection, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()

	create := func(record any) {
		t.Helper()
		if err := tx.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	newUser := func(role models.Role, name string) models.User {
		user := models.User{
			Name: name, Email: fmt.Sprintf("%s-%d@example.test", name, time.Now().UnixNano()), Role: role, Status: models.StatusActive,
		}
		create(&user)
		return user
	}
	buyer := newUser(models.RoleBuyer, "buyer")
	supplier := newUser(models.RoleManufacturer, "supplier")
	outsider := newUser(models.RoleManufacturer, "outsider")
	workshop := models.Workshop{UserID: supplier.ID, Name: "Quotation workshop", Verified: true, VerificationStatus: "approved"}
	create(&workshop)
	rfq := models.RFQ{BuyerID: buyer.ID, Title: "Quote brackets", Deadline: time.Now().Add(time.Hour), Status: models.RFQOpen}
	create(&rfq)
	invitation := models.RFQInvitation{RFQID: rfq.ID, WorkshopID: workshop.ID, Status: models.InvitePending}
	create(&invitation)

	const secret = "quotation-fixture-secret"
	mux := http.NewServeMux()
	RegisterRoutes(mux, tx, config.Config{JWTSecret: secret})
	path := fmt.Sprintf("/api/manufacturer/invitations/%d/quotation", invitation.ID)
	post := func(user models.User, version, price, want int) invitationQuotationView {
		t.Helper()
		token, err := auth.Issue(user.ID, string(user.Role), user.TokenVersion, secret)
		if err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"price_bdt":%d,"quantity":10,"lead_time_days":2,"valid_until":%q,"expected_version":%d}`,
			price, time.Now().Add(48*time.Hour).UTC().Format(time.RFC3339), version)
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("quotation write returned %d, want %d: %s", res.Code, want, res.Body.String())
		}
		var view invitationQuotationView
		if res.Code == http.StatusCreated {
			if err := json.Unmarshal(res.Body.Bytes(), &view); err != nil {
				t.Fatal(err)
			}
		}
		return view
	}

	post(outsider, 0, 1000, http.StatusNotFound)
	post(supplier, 0, 1000, http.StatusForbidden)
	if err := tx.Model(&invitation).Update("status", models.InviteAccepted).Error; err != nil {
		t.Fatal(err)
	}
	first := post(supplier, 0, 1000, http.StatusCreated)
	revision := post(supplier, 1, 950, http.StatusCreated)
	if first.Quotation == nil || revision.Quotation == nil || first.Quotation.Version != 1 ||
		revision.Quotation.Version != 2 || revision.Quotation.PriceBDT != 950 {
		t.Fatal("expected two persisted quotation versions")
	}
	post(supplier, 1, 900, http.StatusConflict)
	if err := tx.Model(&rfq).Update("deadline", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	post(supplier, 2, 900, http.StatusConflict)
	if err := tx.Model(&rfq).Updates(map[string]any{"deadline": time.Now().Add(time.Hour), "status": models.RFQClosed}).Error; err != nil {
		t.Fatal(err)
	}
	post(supplier, 2, 900, http.StatusConflict)

	var count int64
	if err := tx.Model(&models.Quotation{}).Where("rfq_id = ?", rfq.ID).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("expected only two valid quotation versions, got %d: %v", count, err)
	}
}
