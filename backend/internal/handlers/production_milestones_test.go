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

func TestProductionMilestonesAPI(t *testing.T) {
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
	save := func(v any) {
		t.Helper()
		if err := tx.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	suffix := fmt.Sprint(time.Now().UnixNano())
	user := func(name string, role models.Role, status models.AccountStatus) models.User {
		u := models.User{Name: name, Email: name + suffix + "@example.invalid", Role: role, Status: status}
		save(&u)
		return u
	}
	buyer := user("buyer", models.RoleBuyer, models.StatusActive)
	manufacturer := user("manufacturer", models.RoleManufacturer, models.StatusActive)
	outsider := user("outsider", models.RoleManufacturer, models.StatusActive)
	otherBuyer := user("otherbuyer", models.RoleBuyer, models.StatusActive)
	suspended := user("suspended", models.RoleManufacturer, models.StatusSuspended)
	workshop := models.Workshop{UserID: manufacturer.ID, Name: "Milestone Test", Verified: true}
	save(&workshop)
	order := models.ManufacturingOrder{BuyerID: buyer.ID, WorkshopID: workshop.ID, BuyerConfirmed: true, WorkshopConfirmed: true, Status: "in-production"}
	save(&order)
	second := models.ManufacturingOrder{BuyerID: buyer.ID, WorkshopID: workshop.ID, BuyerConfirmed: true, WorkshopConfirmed: true, Status: "in-production"}
	save(&second)
	pending := models.ManufacturingOrder{BuyerID: buyer.ID, WorkshopID: workshop.ID, BuyerConfirmed: true, Status: "awaiting-confirmation"}
	save(&pending)
	const secret = "milestone-api-fixture-secret"
	mux := http.NewServeMux()
	RegisterRoutes(mux, tx, config.Config{JWTSecret: secret, FrontendOrigin: "http://localhost:5173"})
	request := func(method, path string, u models.User, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if u.ID != 0 {
			token, e := auth.Issue(u.ID, string(u.Role), u.TokenVersion, secret)
			if e != nil {
				t.Fatal(e)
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
	path := func(o models.ManufacturingOrder) string { return fmt.Sprintf("/api/orders/%d/milestones", o.ID) }
	payload := func(stage string, date time.Time, requires bool) string {
		b, e := json.Marshal(milestoneCreateInput{Stage: stage, TargetDate: date, RequiresSampleApproval: requires})
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	decode := func(w *httptest.ResponseRecorder) milestoneView {
		t.Helper()
		var m milestoneView
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	future := time.Now().Add(time.Hour).UTC()
	valid := payload("Fabrication", future, true)
	request("GET", path(order), models.User{}, "", 401)
	request("GET", path(order), otherBuyer, "", 404)
	request("GET", path(order), outsider, "", 404)
	request("GET", path(order), suspended, "", 403)
	request("POST", path(order), buyer, valid, 403)
	request("POST", path(order), outsider, valid, 404)
	request("POST", path(pending), manufacturer, valid, 409)
	request("POST", path(order), manufacturer, `{"stage":""}`, 400)
	request("POST", path(order), manufacturer, `{"stage":"a","status":"done"}`, 400)
	request("GET", "/api/orders/abc/milestones", manufacturer, "", 400)
	created := decode(request("POST", path(order), manufacturer, valid, 201))
	if created.Status != "planned" || created.ActualDate != nil || !created.RequiresSampleApproval {
		t.Fatalf("bad create: %+v", created)
	}
	update := fmt.Sprintf("%s/%d", path(order), created.ID)
	request("PATCH", fmt.Sprintf("%s/%d", path(second), created.ID), manufacturer, `{"status":"in-progress"}`, 404)
	request("PATCH", update, buyer, `{"status":"in-progress"}`, 403)
	request("PATCH", update, manufacturer, `{"status":"in-progress"}`, 409)
	sample := models.Sample{OrderID: order.ID, Status: "submitted"}
	save(&sample)
	request("PATCH", update, manufacturer, `{"status":"in-progress"}`, 409)
	if err := tx.Model(&sample).Update("status", "approved").Error; err != nil {
		t.Fatal(err)
	}
	inProgress := decode(request("PATCH", update, manufacturer, `{"status":"in-progress","evidence":"Material received"}`, 200))
	if inProgress.Status != "in-progress" || inProgress.ActualDate == nil || inProgress.Evidence != "Material received" {
		t.Fatalf("bad progress: %+v", inProgress)
	}
	request("PATCH", update, manufacturer, `{"status":"planned"}`, 409)
	request("PATCH", update, manufacturer, `{"status":"overdue"}`, 409)
	request("PATCH", update, manufacturer, `{"requires_sample_approval":false}`, 400)
	done := decode(request("PATCH", update, manufacturer, `{"status":"done"}`, 200))
	if done.Status != "done" || done.ActualDate == nil {
		t.Fatalf("bad done: %+v", done)
	}
	request("PATCH", update, manufacturer, `{"stage":"Changed"}`, 409)
	expired := decode(request("POST", path(order), manufacturer, payload("Finishing", time.Now().Add(-time.Hour), false), 201))
	if expired.Status != "planned" || expired.EffectiveStatus != "overdue" {
		t.Fatalf("bad overdue: %+v", expired)
	}
	var rows []milestoneView
	w := request("GET", path(order), buyer, "", 200)
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil || len(rows) != 2 || rows[0].ID != expired.ID {
		t.Fatalf("timeline: %s", w.Body.String())
	}
	for _, u := range []models.User{buyer, manufacturer, outsider} {
		var orders []productionOrderItem
		w := request("GET", "/api/production/orders", u, "", 200)
		if err := json.Unmarshal(w.Body.Bytes(), &orders); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, o := range orders {
			if o.ID == order.ID {
				found = true
			}
		}
		if found != (u.ID != outsider.ID) {
			t.Fatalf("order access: %s", w.Body.String())
		}
	}
}
