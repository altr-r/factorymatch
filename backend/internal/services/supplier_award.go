package services

import (
	"errors"
	"factorymatch/internal/models"
	"time"
)

var (
	ErrAwardRFQStatus    = errors.New("RFQ must be open or closed to award")
	ErrAwardQuoteInvalid = errors.New("quotation is withdrawn, expired or invalid")
)

// Award eligibility is distinct from accepting new quotations. A buyer may
// award a still-valid existing offer after the RFQ submission deadline.
func ValidateAwardEligibility(rfq models.RFQ, q models.Quotation, now time.Time) error {
	if rfq.Status != models.RFQOpen && rfq.Status != models.RFQClosed {
		return ErrAwardRFQStatus
	}
	if q.RFQID != rfq.ID || q.WorkshopID == 0 || q.Version < 1 || q.Withdrawn || !q.ValidUntil.After(now) || q.PriceBDT <= 0 || q.Quantity <= 0 || q.LeadTimeDays <= 0 {
		return ErrAwardQuoteInvalid
	}
	return nil
}
