package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResendAwardEmail(t *testing.T) {
	for _, tc := range []struct {
		name     string
		selected bool
		testTo   string
		status   int
		body     string
		wantErr  bool
	}{
		{"winner", true, "", 200, `{"id":"test-message"}`, false},
		{"loser", false, "", 200, `{"id":"test-message"}`, false},
		{"test override", true, "me@example.invalid", 200, `{"id":"test-message"}`, false},
		{"provider rejection", false, "", 429, `{"message":"secret details"}`, true},
		{"malformed response", true, "", 200, `{}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test-key" || r.Header.Get("Content-Type") != "application/json" {
					t.Error("incorrect request")
				}
				if !strings.Contains(r.Header.Get("Idempotency-Key"), "7-3") {
					t.Error("missing recipient-specific idempotency key")
				}
				var payload struct {
					From    string
					To      []string
					Subject string
					Text    string
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				wantTo := "supplier@example.invalid"
				if tc.testTo != "" {
					wantTo = tc.testTo
					if !strings.HasPrefix(payload.Subject, "[LOCAL TEST]") {
						t.Error("missing test subject")
					}
				}
				if payload.From != "FactoryMatch <onboarding@resend.dev>" || len(payload.To) != 1 || payload.To[0] != wantTo {
					t.Error("incorrect addresses")
				}
				wantText := "was not selected"
				if tc.selected {
					wantText = "was selected"
				}
				if !strings.Contains(payload.Text, wantText) || !strings.Contains(payload.Text, "RFQ #9") {
					t.Error("incorrect outcome")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			m := NewResendMailer("test-key", "FactoryMatch <onboarding@resend.dev>", tc.testTo)
			m.endpoint = server.URL
			id, err := m.SendAward(context.Background(), AwardEmail{AwardID: 7, RFQID: 9, UserID: 3, Email: "supplier@example.invalid", Selected: tc.selected})
			if (err != nil) != tc.wantErr || (!tc.wantErr && id != "test-message") {
				t.Fatalf("id=%q error=%v", id, err)
			}
			if err != nil && strings.Contains(err.Error(), "secret details") {
				t.Error("provider body leaked")
			}
		})
	}
}
