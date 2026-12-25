package steadfast

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateOrderAndStatusByInvoice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Api-Key") != "test-key" || r.Header.Get("Secret-Key") != "test-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"bad credentials"}`))
			return
		}
		switch r.URL.Path {
		case "/create_order":
			if r.Method != http.MethodPost {
				t.Fatalf("method: %s", r.Method)
			}
			var body CreateOrderRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Invoice != "FM-O1-D1" || body.CODAmount != 0 {
				t.Fatalf("unexpected body: %+v", body)
			}
			_, _ = w.Write([]byte(`{"consignment":{"consignment_id":12345},"tracking_code":"FM-TRACK-1","status":"pending","message":"Booked"}`))
		case "/status_by_invoice/FM-O1-D1":
			_, _ = w.Write([]byte(`{"consignment_id":12345,"tracking_code":"FM-TRACK-1","status":"delivered","tracking_message":"Delivered","updated_at":"2026-12-24 04:00:00"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := New(Config{
		BaseURL:    server.URL,
		APIKey:     "test-key",
		SecretKey:  "test-secret",
		HTTPClient: server.Client(),
	})
	created, err := client.CreateOrder(context.Background(), CreateOrderRequest{
		Invoice:          "FM-O1-D1",
		RecipientName:    "Buyer",
		RecipientPhone:   "01712345678",
		RecipientAddress: "Dhaka",
		CODAmount:        0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ConsignmentID == nil || *created.ConsignmentID != 12345 {
		t.Fatalf("consignment: %+v", created)
	}
	if created.TrackingCode != "FM-TRACK-1" || created.Status != "pending" {
		t.Fatalf("create result: %+v", created)
	}

	status, err := client.StatusByInvoice(context.Background(), "FM-O1-D1")
	if err != nil {
		t.Fatal(err)
	}
	if status.Status != "delivered" || status.TrackingCode != "FM-TRACK-1" || status.UpdatedAt == nil {
		t.Fatalf("status result: %+v", status)
	}
}

func TestClientRequiresCredentials(t *testing.T) {
	client := New(Config{})
	if client.Configured() {
		t.Fatal("empty client unexpectedly configured")
	}
	if _, err := client.CreateOrder(context.Background(), CreateOrderRequest{}); err == nil {
		t.Fatal("create should fail without credentials")
	}
}

func TestCreateOrderParsesNestedConsignment(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":200,"message":"Consignment has been created successfully.","consignment":{"consignment_id":1424107,"invoice":"ORD-2026-9001","tracking_code":"15BAEB8A","status":"in_review"}}`))
	}))
	defer server.Close()
	client := New(Config{BaseURL: server.URL, APIKey: "key", SecretKey: "secret", HTTPClient: server.Client()})
	result, err := client.CreateOrder(context.Background(), CreateOrderRequest{Invoice: "ORD-2026-9001"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ConsignmentID == nil || *result.ConsignmentID != 1424107 {
		t.Fatalf("consignment: %+v", result)
	}
	if result.TrackingCode != "15BAEB8A" || result.Status != "in_review" || result.Invoice != "ORD-2026-9001" {
		t.Fatalf("nested result: %+v", result)
	}
}

func TestUnauthorizedErrorIsSanitized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("Unauthorized Access"))
	}))
	defer server.Close()
	client := New(Config{BaseURL: server.URL, APIKey: "invalid", SecretKey: "invalid", HTTPClient: server.Client()})
	_, err := client.CreateOrder(context.Background(), CreateOrderRequest{})
	var apiErr *APIError
	if err == nil {
		t.Fatal("expected provider error")
	}
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError: %v", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Message != "Unauthorized Access" {
		t.Fatalf("unexpected API error: %+v", apiErr)
	}
}
