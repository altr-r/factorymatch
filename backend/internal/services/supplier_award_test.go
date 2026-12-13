package services

import (
	"factorymatch/internal/models"
	"testing"
	"time"
)

func TestValidateAwardEligibility(t *testing.T) {
	now := time.Now()
	rfq := models.RFQ{ID: 1, Status: models.RFQOpen, Deadline: now.Add(-time.Hour)}
	quote := models.Quotation{RFQID: 1, WorkshopID: 2, Version: 1, Quantity: 10, PriceBDT: 1000, LeadTimeDays: 3, ValidUntil: now.Add(time.Hour)}
	for _, tc := range []struct {
		name string
		edit func(*models.RFQ, *models.Quotation)
		ok   bool
	}{
		{"open_after_deadline", func(*models.RFQ, *models.Quotation) {}, true},
		{"closed", func(r *models.RFQ, q *models.Quotation) { r.Status = models.RFQClosed }, true},
		{"draft", func(r *models.RFQ, q *models.Quotation) { r.Status = models.RFQDraft }, false},
		{"cancelled", func(r *models.RFQ, q *models.Quotation) { r.Status = models.RFQCancelled }, false},
		{"awarded", func(r *models.RFQ, q *models.Quotation) { r.Status = models.RFQAwarded }, false},
		{"expired", func(r *models.RFQ, q *models.Quotation) { q.ValidUntil = now }, false},
		{"withdrawn", func(r *models.RFQ, q *models.Quotation) { q.Withdrawn = true }, false},
		{"other_rfq", func(r *models.RFQ, q *models.Quotation) { q.RFQID = 9 }, false},
		{"zero_price", func(r *models.RFQ, q *models.Quotation) { q.PriceBDT = 0 }, false},
		{"zero_quantity", func(r *models.RFQ, q *models.Quotation) { q.Quantity = 0 }, false},
		{"zero_lead_time", func(r *models.RFQ, q *models.Quotation) { q.LeadTimeDays = 0 }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, q := rfq, quote
			tc.edit(&r, &q)
			if got := ValidateAwardEligibility(r, q, now) == nil; got != tc.ok {
				t.Fatalf("eligible=%v want %v", got, tc.ok)
			}
		})
	}
}
