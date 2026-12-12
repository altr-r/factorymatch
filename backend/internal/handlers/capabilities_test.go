package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"factorymatch/internal/auth"
	"factorymatch/internal/config"
	"factorymatch/internal/db"
	"factorymatch/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestValidateCapability(t *testing.T) {
	valid := capabilityRequest{
		Process:      " CNC machining ",
		Material:     "Aluminium",
		MachineType:  "3-axis mill",
		MinDimension: "1 x 2 x 3 cm",
		MaxDimension: "100 x 200 x 300 mm",
		MOQ:          1,
		LeadTimeDays: 5,
	}

	if message := validateCapability(&valid); message != "" {
		t.Fatalf("valid capability rejected: %s", message)
	}
	if valid.Process != "CNC machining" ||
		valid.MinDimension != "10 x 20 x 30 mm" {
		t.Fatalf("capability was not normalized: %+v", valid)
	}

	tests := []struct {
		name   string
		modify func(*capabilityRequest)
	}{
		{"missing process", func(req *capabilityRequest) { req.Process = " " }},
		{"missing material", func(req *capabilityRequest) { req.Material = "" }},
		{"missing machine", func(req *capabilityRequest) { req.MachineType = "" }},
		{"process too long", func(req *capabilityRequest) { req.Process = strings.Repeat("a", 101) }},
		{"MOQ too large", func(req *capabilityRequest) { req.MOQ = maxCapabilityMOQ + 1 }},
		{"lead time too large", func(req *capabilityRequest) { req.LeadTimeDays = maxCapabilityLeadTimeDays + 1 }},
		{"zero MOQ", func(req *capabilityRequest) { req.MOQ = 0 }},
		{"negative lead time", func(req *capabilityRequest) { req.LeadTimeDays = -1 }},
		{"invalid dimension format", func(req *capabilityRequest) { req.MinDimension = "10 mm" }},
		{"reversed dimension range", func(req *capabilityRequest) { req.MinDimension = "101 x 20 x 30 mm" }},
		{"dimension overflow", func(req *capabilityRequest) {
			req.MaxDimension = strings.Repeat("9", 400) + " x 200 x 300 mm"
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := capabilityRequest{
				Process: "CNC", Material: "Aluminium", MachineType: "Mill",
				MinDimension: "10 x 20 x 30 mm", MaxDimension: "100 x 200 x 300 mm",
				MOQ: 1, LeadTimeDays: 1,
			}
			test.modify(&req)
			if message := validateCapability(&req); message == "" {
				t.Fatal("invalid capability was accepted")
			}
		})
	}

	t.Run("multibyte process within character limit", func(t *testing.T) {
		req := capabilityRequest{
			Process: strings.Repeat("ক", 100), Material: "Aluminium", MachineType: "Mill",
			MinDimension: "10 x 20 x 30 mm", MaxDimension: "100 x 200 x 300 mm",
			MOQ: maxCapabilityMOQ, LeadTimeDays: maxCapabilityLeadTimeDays,
		}
		if message := validateCapability(&req); message != "" {
			t.Fatalf("100-rune process at numeric bounds rejected: %s", message)
		}
	})

	t.Run("dimension unit case insensitive", func(t *testing.T) {
		req := capabilityRequest{
			Process: "CNC", Material: "Aluminium", MachineType: "Mill",
			MinDimension: "1 x 2 x 3 CM", MaxDimension: "100 x 200 x 300 mm",
			MOQ: 1, LeadTimeDays: 1,
		}
		if message := validateCapability(&req); message != "" {
			t.Fatalf("uppercase unit rejected: %s", message)
		}
		if req.MinDimension != "10 x 20 x 30 mm" {
			t.Fatalf("uppercase unit was not normalized: %q", req.MinDimension)
		}
	})
}

func openCapabilityTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("could not connect to test database: %v", err)
	}
	if err := db.Migrate(database); err != nil {
		t.Fatalf("could not migrate test database: %v", err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		t.Fatalf("could not access SQL database: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return database
}

func TestCapabilityCRUDAPI(t *testing.T) {
	database := openCapabilityTestDB(t)
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatalf("could not begin transaction: %v", tx.Error)
	}
	t.Cleanup(func() { _ = tx.Rollback().Error })

	owner := models.User{Name: "Capability Owner", Email: "cap-owner-test@example.test", Role: models.RoleManufacturer, Status: models.StatusActive}
	other := models.User{Name: "Other Manufacturer", Email: "cap-other-test@example.test", Role: models.RoleManufacturer, Status: models.StatusActive}
	buyer := models.User{Name: "Capability Buyer", Email: "cap-buyer-test@example.test", Role: models.RoleBuyer, Status: models.StatusActive}
	for _, user := range []*models.User{&owner, &other, &buyer} {
		if err := tx.Create(user).Error; err != nil {
			t.Fatalf("could not create test user: %v", err)
		}
	}
	workshop := models.Workshop{UserID: owner.ID, Name: "Owner Workshop", Address: "Dhaka"}
	otherWorkshop := models.Workshop{UserID: other.ID, Name: "Other Workshop", Address: "Dhaka"}
	if err := tx.Create(&workshop).Error; err != nil {
		t.Fatalf("could not create test workshop: %v", err)
	}
	if err := tx.Create(&otherWorkshop).Error; err != nil {
		t.Fatalf("could not create other workshop: %v", err)
	}

	const secret = "capability-test-secret"
	tokenFor := func(user models.User) string {
		t.Helper()
		token, err := auth.Issue(user.ID, string(user.Role), secret)
		if err != nil {
			t.Fatalf("could not issue test token: %v", err)
		}
		return token
	}
	mux := http.NewServeMux()
	RegisterRoutes(mux, tx, config.Config{JWTSecret: secret, FrontendOrigin: "http://localhost:5173"})

	doRequest := func(method, path, token string, body any) *httptest.ResponseRecorder {
		t.Helper()
		var payload bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&payload).Encode(body); err != nil {
				t.Fatalf("could not encode request: %v", err)
			}
		}
		request := httptest.NewRequest(method, path, &payload)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}

	ownerToken := tokenFor(owner)
	otherToken := tokenFor(other)
	buyerToken := tokenFor(buyer)
	path := "/api/workshops/" + uintString(workshop.ID) + "/capabilities"

	if got := doRequest(http.MethodGet, "/api/workshops/not-an-id/capabilities", ownerToken, nil).Code; got != http.StatusBadRequest {
		t.Fatalf("invalid workshop ID status = %d, want 400", got)
	}
	if got := doRequest(http.MethodGet, "/api/workshops/999999999/capabilities", ownerToken, nil).Code; got != http.StatusNotFound {
		t.Fatalf("missing workshop status = %d, want 404", got)
	}
	if got := doRequest(http.MethodGet, path, "", nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list status = %d, want 401", got)
	}
	if got := doRequest(http.MethodGet, path, buyerToken, nil).Code; got != http.StatusForbidden {
		t.Fatalf("buyer list status = %d, want 403", got)
	}
	if got := doRequest(http.MethodGet, path, otherToken, nil).Code; got != http.StatusForbidden {
		t.Fatalf("other manufacturer list status = %d, want 403", got)
	}
	if response := doRequest(http.MethodGet, path, ownerToken, nil); response.Code != http.StatusOK || response.Body.String() != "[]\n" {
		t.Fatalf("empty owner list = %d %q, want 200 []", response.Code, response.Body.String())
	}

	payload := capabilityRequest{
		Process: " CNC machining ", Material: "Aluminium", MachineType: "3-axis mill",
		MinDimension: "1 x 2 x 3 cm", MaxDimension: "100 x 200 x 300 mm",
		MOQ: 10, LeadTimeDays: 14,
	}
	createdResponse := doRequest(http.MethodPost, path, ownerToken, payload)
	if createdResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body %s", createdResponse.Code, createdResponse.Body.String())
	}
	var created models.Capability
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("could not decode created capability: %v", err)
	}
	if created.WorkshopID != workshop.ID || created.MinDimension != "10 x 20 x 30 mm" {
		t.Fatalf("created capability not associated/normalized: %+v", created)
	}
	capabilityPath := path + "/" + uintString(created.ID)

	listResponse := doRequest(http.MethodGet, path, ownerToken, nil)
	var listed []models.Capability
	if listResponse.Code != http.StatusOK || json.Unmarshal(listResponse.Body.Bytes(), &listed) != nil || len(listed) != 1 {
		t.Fatalf("list after create = %d %q", listResponse.Code, listResponse.Body.String())
	}

	if got := doRequest(http.MethodPost, path, ownerToken, payload).Code; got != http.StatusConflict {
		t.Fatalf("duplicate create status = %d, want 409", got)
	}

	invalid := payload
	invalid.MOQ = 0
	if got := doRequest(http.MethodPost, path, ownerToken, invalid).Code; got != http.StatusBadRequest {
		t.Fatalf("invalid create status = %d, want 400", got)
	}
	if got := doRequest(http.MethodPut, capabilityPath, ownerToken, invalid).Code; got != http.StatusBadRequest {
		t.Fatalf("invalid update status = %d, want 400", got)
	}
	if got := doRequest(http.MethodPut, capabilityPath, otherToken, payload).Code; got != http.StatusForbidden {
		t.Fatalf("other manufacturer update status = %d, want 403", got)
	}

	payload.Process = "Laser cutting"
	payload.MOQ = 25
	updatedResponse := doRequest(http.MethodPut, capabilityPath, ownerToken, payload)
	var updated models.Capability
	if updatedResponse.Code != http.StatusOK || json.Unmarshal(updatedResponse.Body.Bytes(), &updated) != nil {
		t.Fatalf("update failed: %d %s", updatedResponse.Code, updatedResponse.Body.String())
	}
	if updated.Process != "Laser cutting" || updated.MOQ != 25 || updated.WorkshopID != workshop.ID {
		t.Fatalf("updated capability fields are incorrect: %+v", updated)
	}
	var persisted models.Capability
	if err := tx.First(&persisted, created.ID).Error; err != nil {
		t.Fatalf("could not reload updated capability: %v", err)
	}
	if persisted.Process != "Laser cutting" || persisted.MOQ != 25 {
		t.Fatalf("updated capability was not persisted: %+v", persisted)
	}

	if got := doRequest(http.MethodDelete, capabilityPath, otherToken, nil).Code; got != http.StatusForbidden {
		t.Fatalf("other manufacturer delete status = %d, want 403", got)
	}
	if err := tx.Model(&models.User{}).Where("id = ?", owner.ID).
		Update("status", models.StatusSuspended).Error; err != nil {
		t.Fatalf("could not suspend owner: %v", err)
	}
	for _, attempt := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, path, nil},
		{http.MethodPost, path, payload},
		{http.MethodPut, capabilityPath, payload},
		{http.MethodDelete, capabilityPath, nil},
	} {
		if got := doRequest(attempt.method, attempt.path, ownerToken, attempt.body).Code; got != http.StatusForbidden {
			t.Fatalf("suspended owner %s status = %d, want 403", attempt.method, got)
		}
	}
	if err := tx.Model(&models.User{}).Where("id = ?", owner.ID).
		Update("status", models.StatusActive).Error; err != nil {
		t.Fatalf("could not reactivate owner: %v", err)
	}
	if response := doRequest(http.MethodDelete, capabilityPath, ownerToken, nil); response.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body %s", response.Code, response.Body.String())
	}
	if got := doRequest(http.MethodDelete, capabilityPath, ownerToken, nil).Code; got != http.StatusNotFound {
		t.Fatalf("repeat delete status = %d, want 404", got)
	}
	var count int64
	if err := tx.Model(&models.Capability{}).Where("id = ?", created.ID).Count(&count).Error; err != nil {
		t.Fatalf("could not verify database persistence: %v", err)
	}
	if count != 0 {
		t.Fatalf("deleted capability remains in database")
	}
	cascadeCapability := models.Capability{
		WorkshopID: workshop.ID, Process: "Milling", Material: "Steel",
		MachineType: "Mill", MinDimension: "1 x 1 x 1 mm",
		MaxDimension: "10 x 10 x 10 mm", MOQ: 1, LeadTimeDays: 1,
	}
	if err := tx.Create(&cascadeCapability).Error; err != nil {
		t.Fatalf("could not create cascade test capability: %v", err)
	}
	if err := tx.Delete(&workshop).Error; err != nil {
		t.Fatalf("could not delete test workshop: %v", err)
	}
	if err := tx.Model(&models.Capability{}).Where("id = ?", cascadeCapability.ID).Count(&count).Error; err != nil {
		t.Fatalf("could not verify cascade deletion: %v", err)
	}
	if count != 0 {
		t.Fatal("capability was not deleted when its workshop was deleted")
	}
}

func uintString(value uint) string {
	return strconv.FormatUint(uint64(value), 10)
}
