package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"factorymatch/internal/auth"
	"factorymatch/internal/cloudinary"
	"factorymatch/internal/config"
	"factorymatch/internal/models"
	"factorymatch/internal/services"
	"factorymatch/internal/testsupport"
)

type inspectionTestStorage struct {
	uploaded  []string
	destroyed []string
}

func (s *inspectionTestStorage) Upload(_ context.Context, req cloudinary.UploadRequest) (cloudinary.UploadResult, error) {
	s.uploaded = append(s.uploaded, req.PublicID)
	return cloudinary.UploadResult{
		PublicID: req.PublicID, ResourceType: "raw",
		DeliveryType: "authenticated", Format: filepath.Ext(req.Filename)[1:],
	}, nil
}

func (s *inspectionTestStorage) Destroy(_ context.Context, publicID string) error {
	s.destroyed = append(s.destroyed, publicID)
	return nil
}

func (s *inspectionTestStorage) DownloadURL(publicID, format string, _ time.Time) (string, error) {
	return "https://storage.example/" + publicID + "." + format, nil
}

func (s *inspectionTestStorage) ViewURL(publicID, format string, _ time.Time) (string, error) {
	return "https://storage.example/" + publicID + "." + format, nil
}

func TestQualityInspectionAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	database, err := testsupport.Open(dsn)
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
	save := func(value any) {
		t.Helper()
		if err := tx.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	suffix := fmt.Sprint(time.Now().UnixNano())
	makeUser := func(name string, role models.Role) models.User {
		user := models.User{
			Name: name, Email: name + suffix + "@example.invalid",
			Role: role, Status: models.StatusActive,
		}
		save(&user)
		return user
	}
	buyer := makeUser("inspection-buyer", models.RoleBuyer)
	otherBuyer := makeUser("inspection-other-buyer", models.RoleBuyer)
	manufacturer := makeUser("inspection-manufacturer", models.RoleManufacturer)
	outsider := makeUser("inspection-outsider", models.RoleManufacturer)
	admin := makeUser("inspection-admin", models.RoleAdmin)
	workshop := models.Workshop{UserID: manufacturer.ID, Name: "Inspection Test"}
	save(&workshop)
	order := models.ManufacturingOrder{BuyerID: buyer.ID, WorkshopID: workshop.ID, Status: "in-production"}
	save(&order)
	otherOrder := models.ManufacturingOrder{BuyerID: otherBuyer.ID, WorkshopID: workshop.ID, Status: "in-production"}
	save(&otherOrder)

	const secret = "quality-inspection-test-secret"
	storage := &inspectionTestStorage{}
	handler := &Handler{DB: tx, JWTSecret: secret, storage: storage}
	mux := http.NewServeMux()
	handler.registerRoutes(mux, config.Config{JWTSecret: secret, FrontendOrigin: "http://localhost:5173"})
	orderPath := fmt.Sprintf("/api/orders/%d/inspections", order.ID)
	otherOrderPath := fmt.Sprintf("/api/orders/%d/inspections", otherOrder.ID)
	request := func(method, path string, user models.User, body *bytes.Buffer, contentType string, want int) *httptest.ResponseRecorder {
		t.Helper()
		var requestBody io.Reader
		if body != nil {
			requestBody = body
		}
		req := httptest.NewRequest(method, path, requestBody)
		req.Header.Set("Content-Type", contentType)
		if user.ID != 0 {
			token, issueErr := auth.Issue(user.ID, string(user.Role), user.TokenVersion, secret)
			if issueErr != nil {
				t.Fatal(issueErr)
			}
			req.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, req)
		if recorder.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, recorder.Code, want, recorder.Body.String())
		}
		return recorder
	}
	jsonRequest := func(method, path string, user models.User, body string, want int) *httptest.ResponseRecorder {
		return request(method, path, user, bytes.NewBufferString(body), "application/json", want)
	}
	createForm := func(filename string, photo []byte, issueNotes string) (*bytes.Buffer, string) {
		t.Helper()
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		_ = writer.WriteField("checklist", "Dimensions verified")
		_ = writer.WriteField("results", "Length: 20 mm; measured: 20.1 mm")
		_ = writer.WriteField("issue_notes", issueNotes)
		file, err := writer.CreateFormFile("photos", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(photo); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		return body, writer.FormDataContentType()
	}
	type inspectionResult struct {
		ID          uint  `json:"id"`
		CreatedByID *uint `json:"created_by_id"`
		Photos      []struct {
			ID uint `json:"id"`
		} `json:"photos"`
		Issues []struct {
			ID     uint   `json:"id"`
			Status string `json:"status"`
			Events []struct {
				Action     string `json:"action"`
				FromStatus string `json:"from_status"`
				ToStatus   string `json:"to_status"`
				Comment    string `json:"comment"`
				ActorID    uint   `json:"actor_id"`
			} `json:"events"`
		} `json:"issues"`
	}
	decode := func(body []byte) inspectionResult {
		t.Helper()
		var result inspectionResult
		if err := json.Unmarshal(body, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}

	request(http.MethodGet, orderPath, models.User{}, nil, "", http.StatusUnauthorized)
	request(http.MethodGet, orderPath, otherBuyer, nil, "", http.StatusNotFound)
	request(http.MethodGet, orderPath, outsider, nil, "", http.StatusNotFound)
	request(http.MethodGet, orderPath, admin, nil, "", http.StatusForbidden)

	form, contentType := createForm(`..\inspection.jpg`, []byte{0xff, 0xd8, 0xff, 0x00}, "Surface finish has visible scratches")
	created := decode(request(http.MethodPost, orderPath, manufacturer, form, contentType, http.StatusCreated).Body.Bytes())
	if created.CreatedByID == nil || *created.CreatedByID != manufacturer.ID || len(created.Photos) != 1 || len(created.Issues) != 1 || created.Issues[0].Status != services.QualityIssueOpen {
		t.Fatalf("unexpected inspection response: %+v", created)
	}
	if len(storage.uploaded) != 1 {
		t.Fatalf("expected one private photo upload, got %d", len(storage.uploaded))
	}
	var photo models.InspectionPhoto
	if err := tx.First(&photo, created.Photos[0].ID).Error; err != nil {
		t.Fatalf("inspection photo metadata was not persisted: %v", err)
	}
	if photo.UploadedByID != manufacturer.ID || photo.CloudinaryPublicID == "" || photo.Format != "jpg" {
		t.Fatalf("unexpected inspection photo metadata: %+v", photo)
	}

	invalidPhoto, invalidPhotoType := createForm("inspection.txt", []byte("not an image"), "")
	request(http.MethodPost, orderPath, buyer, invalidPhoto, invalidPhotoType, http.StatusBadRequest)
	mismatchedPhoto, mismatchedPhotoType := createForm("inspection.txt", []byte{0xff, 0xd8, 0xff, 0x00}, "")
	request(http.MethodPost, orderPath, buyer, mismatchedPhoto, mismatchedPhotoType, http.StatusBadRequest)
	oversizedPhoto, oversizedPhotoType := createForm("inspection.jpg", bytes.Repeat([]byte{0xff}, maxInspectionPhotoBytes+1), "")
	request(http.MethodPost, orderPath, buyer, oversizedPhoto, oversizedPhotoType, http.StatusRequestEntityTooLarge)
	emptyPhotoForm := &bytes.Buffer{}
	emptyPhotoWriter := multipart.NewWriter(emptyPhotoForm)
	_ = emptyPhotoWriter.WriteField("checklist", "Packaging checked")
	_ = emptyPhotoWriter.WriteField("results", "Quantity measured")
	if err := emptyPhotoWriter.Close(); err != nil {
		t.Fatal(err)
	}
	buyerCreated := decode(request(http.MethodPost, orderPath, buyer, emptyPhotoForm, emptyPhotoWriter.FormDataContentType(), http.StatusCreated).Body.Bytes())
	if buyerCreated.CreatedByID == nil || *buyerCreated.CreatedByID != buyer.ID || len(buyerCreated.Photos) != 0 {
		t.Fatalf("buyer inspection creation failed: %+v", buyerCreated)
	}

	for _, participant := range []models.User{buyer, manufacturer} {
		var records []inspectionResult
		response := request(http.MethodGet, orderPath, participant, nil, "", http.StatusOK)
		if err := json.Unmarshal(response.Body.Bytes(), &records); err != nil || len(records) != 2 {
			t.Fatalf("participant cannot view inspection: %s (%v)", response.Body.String(), err)
		}
	}
	jsonRequest(http.MethodPost, orderPath, outsider, `{"checklist":"x","results":"y"}`, http.StatusNotFound)
	jsonRequest(http.MethodPost, orderPath, manufacturer, `{"checklist":"x","results":"y"}`, http.StatusBadRequest)

	issuePath := fmt.Sprintf("%s/%d/issues/%d", orderPath, created.ID, created.Issues[0].ID)
	jsonRequest(http.MethodPost, issuePath+"/flag", manufacturer, `{"comment":"flag"}`, http.StatusForbidden)
	jsonRequest(http.MethodPost, issuePath+"/flag", buyer, `{"comment":""}`, http.StatusBadRequest)
	flagged := decode(jsonRequest(http.MethodPost, issuePath+"/flag", buyer, `{"comment":"Please review the surface finish."}`, http.StatusOK).Body.Bytes())
	if flagged.Issues[0].Status != services.QualityIssueUnderReview {
		t.Fatalf("issue was not flagged: %+v", flagged.Issues[0])
	}
	jsonRequest(http.MethodPost, issuePath+"/resolve", buyer, `{"resolution":"Reworked"}`, http.StatusForbidden)
	jsonRequest(http.MethodPost, issuePath+"/resolve", manufacturer, `{"resolution":""}`, http.StatusBadRequest)
	resolved := decode(jsonRequest(http.MethodPost, issuePath+"/resolve", manufacturer, `{"resolution":"Surface refinished and reinspected."}`, http.StatusOK).Body.Bytes())
	if resolved.Issues[0].Status != services.QualityIssueResolved {
		t.Fatalf("issue was not resolved: %+v", resolved.Issues[0])
	}
	closed := decode(jsonRequest(http.MethodPost, issuePath+"/close", buyer, `{"comment":"Reviewed resolution."}`, http.StatusOK).Body.Bytes())
	if closed.Issues[0].Status != services.QualityIssueClosed || len(closed.Issues[0].Events) != 4 {
		t.Fatalf("issue history was not retained: %+v", closed.Issues[0])
	}
	wantStatuses := []string{
		services.QualityIssueOpen, services.QualityIssueUnderReview,
		services.QualityIssueResolved, services.QualityIssueClosed,
	}
	for index, status := range wantStatuses {
		if closed.Issues[0].Events[index].ToStatus != status {
			t.Fatalf("issue event %d has status %q, want %q", index, closed.Issues[0].Events[index].ToStatus, status)
		}
	}
	if closed.Issues[0].Events[2].Comment != "Surface refinished and reinspected." ||
		closed.Issues[0].Events[2].ActorID != manufacturer.ID {
		t.Fatalf("resolution actor or note missing from issue history: %+v", closed.Issues[0].Events[2])
	}
	jsonRequest(http.MethodPost, issuePath+"/close", buyer, `{}`, http.StatusConflict)

	photoPath := fmt.Sprintf("%s/%d/photos/%d/view-url", orderPath, created.ID, created.Photos[0].ID)
	request(http.MethodGet, photoPath, buyer, nil, "", http.StatusOK)
	request(http.MethodGet, fmt.Sprintf("%s/%d/photos/%d/view-url", otherOrderPath, created.ID, created.Photos[0].ID), otherBuyer, nil, "", http.StatusNotFound)
	if len(storage.destroyed) != 0 {
		t.Fatalf("unexpected storage cleanup: %+v", storage.destroyed)
	}
}
