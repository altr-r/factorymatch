package services

import (
	"errors"
	"factorymatch/internal/models"
	"testing"
	"time"
)

func TestValidateRFQStatusChange(t *testing.T) {
	states := []models.RFQStatus{models.RFQDraft, models.RFQOpen, models.RFQClosed, models.RFQAwarded, models.RFQCancelled, "unknown"}
	for _, from := range states {
		for _, to := range states {
			want := (to == models.RFQClosed && (from == models.RFQOpen || from == models.RFQClosed)) || (to == models.RFQCancelled && (from == models.RFQDraft || from == models.RFQOpen || from == models.RFQClosed || from == models.RFQCancelled))
			t.Run(string(from)+"_to_"+string(to), func(t *testing.T) {
				err := ValidateRFQStatusChange(from, to)
				if (err == nil) != want {
					t.Fatalf("want allowed=%v; got %v", want, err)
				}
			})
		}
	}
}

func TestValidateQuotationWindow(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name     string
		status   models.RFQStatus
		deadline time.Time
		want     error
	}{
		{"open_future", models.RFQOpen, now.Add(time.Second), nil},
		{"open_exact", models.RFQOpen, now, ErrRFQDeadline},
		{"open_past", models.RFQOpen, now.Add(-time.Second), ErrRFQDeadline},
		{"open_missing", models.RFQOpen, time.Time{}, ErrRFQDeadline},
		{"draft", models.RFQDraft, now.Add(time.Hour), ErrRFQNotOpen},
		{"closed", models.RFQClosed, now.Add(time.Hour), ErrRFQNotOpen},
		{"cancelled", models.RFQCancelled, now.Add(time.Hour), ErrRFQNotOpen},
		{"awarded", models.RFQAwarded, now.Add(time.Hour), ErrRFQNotOpen},
		{"unknown", "unknown", now.Add(time.Hour), ErrRFQNotOpen},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateQuotationWindow(models.RFQ{Status: tc.status, Deadline: tc.deadline}, now); !errors.Is(err, tc.want) {
				t.Fatalf("want %v; got %v", tc.want, err)
			}
		})
	}
}
