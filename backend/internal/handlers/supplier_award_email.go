package handlers

import (
	"context"
	"log"
	"time"

	"factorymatch/internal/models"
	"factorymatch/internal/services"
)

type awardEmailSummary struct {
	Accepted int    `json:"accepted"`
	Failed   int    `json:"failed"`
	Status   string `json:"status"`
}

// Called only for a newly committed award, never for an idempotent replay.
// The caller gets a summary, not recipient addresses or provider error bodies.
func (h *Handler) notifySupplierAward(ctx context.Context, award models.SupplierAward, winnerUserID uint) *awardEmailSummary {
	if h.AwardMailer == nil {
		return &awardEmailSummary{Status: "disabled"}
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	var recipients []struct {
		ID    uint
		Email string
	}
	err := h.DB.WithContext(ctx).Table("users").Select("DISTINCT users.id, users.email").Joins("JOIN workshops ON workshops.user_id = users.id").Joins("JOIN quotations ON quotations.workshop_id = workshops.id").Where("quotations.rfq_id = ? AND users.role = ? AND users.status = ?", award.RFQID, models.RoleManufacturer, models.StatusActive).Order("users.id").Scan(&recipients).Error
	if err != nil {
		log.Printf("award %d: could not load notification recipients", award.ID)
		return &awardEmailSummary{Status: "recipient_lookup_failed"}
	}
	result := &awardEmailSummary{Status: "complete"}
	for _, r := range recipients {
		if r.Email == "" {
			result.Failed++
			continue
		}
		id, err := h.AwardMailer.SendAward(ctx, services.AwardEmail{AwardID: award.ID, AwardCreatedAt: award.CreatedAt, RFQID: award.RFQID, UserID: r.ID, Email: r.Email, Selected: r.ID == winnerUserID})
		if err != nil {
			result.Failed++
			log.Printf("award %d user %d: notification failed: %v", award.ID, r.ID, err)
			continue
		}
		result.Accepted++
		log.Printf("award %d user %d: notification accepted by Resend (%s)", award.ID, r.ID, id)
	}
	if result.Failed > 0 {
		result.Status = "partial_or_failed"
	}
	if len(recipients) == 0 {
		result.Status = "no_recipients"
	}
	return result
}
