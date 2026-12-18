package services

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"factorymatch/internal/models"
)

const (
	MilestonePlanned    = "planned"
	MilestoneInProgress = "in-progress"
	MilestoneDone       = "done"
	MilestoneOverdue    = "overdue"
)

var (
	ErrMilestoneInput      = errors.New("stage (1–120 characters), a target date and evidence of at most 2000 characters are required to be valid")
	ErrMilestoneTransition = errors.New("invalid milestone status transition or completed milestone edit")
	ErrProductionOrder     = errors.New("order must be confirmed by both parties and in production")
	ErrMilestoneSample     = errors.New("an approved sample is required before production progresses")
)

func ValidateMilestoneFields(m *models.Milestone) error {
	m.Stage = strings.TrimSpace(m.Stage)
	m.Evidence = strings.TrimSpace(m.Evidence)
	if m.Stage == "" || utf8.RuneCountInString(m.Stage) > 120 || m.TargetDate.IsZero() || m.TargetDate.Year() < 1 || m.TargetDate.Year() > 9999 || utf8.RuneCountInString(m.Evidence) > 2000 {
		return ErrMilestoneInput
	}
	return nil
}

// Overdue is derived on reads, preserving the underlying lifecycle state.
func EffectiveMilestoneStatus(m models.Milestone, now time.Time) string {
	if (m.Status == MilestonePlanned || m.Status == MilestoneInProgress) && !m.TargetDate.IsZero() && !now.Before(m.TargetDate) {
		return MilestoneOverdue
	}
	return m.Status
}

func ValidateMilestoneTransition(from, to string) error {
	switch from {
	case MilestonePlanned:
		if to == MilestonePlanned || to == MilestoneInProgress || to == MilestoneDone {
			return nil
		}
	case MilestoneInProgress:
		if to == MilestoneInProgress || to == MilestoneDone {
			return nil
		}
	case MilestoneDone:
		if to == MilestoneDone {
			return nil
		}
	}
	return ErrMilestoneTransition
}

func ValidateProductionOrder(order models.ManufacturingOrder) error {
	if !order.BuyerConfirmed || !order.WorkshopConfirmed || order.Status != "in-production" {
		return ErrProductionOrder
	}
	return nil
}
