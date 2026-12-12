package services

import (
	"errors"
	"time"

	"factorymatch/internal/models"
)

var (
	ErrRFQTransition = errors.New("invalid RFQ status transition")
	ErrRFQNotOpen    = errors.New("RFQ is not open for quotations")
	ErrRFQDeadline   = errors.New("RFQ quotation deadline has passed or is missing")
)

// ValidateRFQStatusChange covers the buyer's close and cancel actions only.
// Publishing belongs to 2.1 and awarding belongs to 3.4. A repeat of an
// already successful close/cancel is idempotent.
func ValidateRFQStatusChange(from, to models.RFQStatus) error {
	switch to {
	case models.RFQClosed:
		if from == models.RFQOpen || from == models.RFQClosed {
			return nil
		}
	case models.RFQCancelled:
		if from == models.RFQDraft || from == models.RFQOpen || from == models.RFQClosed || from == models.RFQCancelled {
			return nil
		}
	}
	return ErrRFQTransition
}

// ValidateQuotationWindow must be called inside the quotation submission or
// revision transaction, after locking the RFQ row FOR UPDATE and before writing.
// The deadline is exclusive: at the exact deadline submissions stop.
func ValidateQuotationWindow(rfq models.RFQ, now time.Time) error {
	if rfq.Status != models.RFQOpen {
		return ErrRFQNotOpen
	}
	if rfq.Deadline.IsZero() || !now.Before(rfq.Deadline) {
		return ErrRFQDeadline
	}
	return nil
}
