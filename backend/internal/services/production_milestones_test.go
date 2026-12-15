package services

import (
	"factorymatch/internal/models"
	"strings"
	"testing"
	"time"
)

func TestMilestoneRules(t *testing.T) {
	now := time.Now().UTC()
	m := models.Milestone{Stage: " Fabrication ", TargetDate: now.Add(time.Hour), Status: MilestonePlanned}
	if err := ValidateMilestoneFields(&m); err != nil || m.Stage != "Fabrication" {
		t.Fatalf("validation: %+v %v", m, err)
	}
	for _, bad := range []models.Milestone{{Stage: "", TargetDate: now}, {Stage: "stage"}, {Stage: strings.Repeat("a", 121), TargetDate: now}, {Stage: "stage", TargetDate: now, Evidence: strings.Repeat("a", 2001)}} {
		if ValidateMilestoneFields(&bad) == nil {
			t.Fatal("invalid milestone accepted")
		}
	}
	for _, tc := range []struct {
		from, to string
		ok       bool
	}{
		{MilestonePlanned, MilestoneInProgress, true}, {MilestonePlanned, MilestoneDone, true}, {MilestoneInProgress, MilestoneDone, true}, {MilestoneInProgress, MilestonePlanned, false}, {MilestoneDone, MilestoneInProgress, false}, {MilestonePlanned, MilestoneOverdue, false}, {"unknown", MilestoneDone, false},
	} {
		if (ValidateMilestoneTransition(tc.from, tc.to) == nil) != tc.ok {
			t.Errorf("transition %s -> %s", tc.from, tc.to)
		}
	}
	for _, tc := range []struct {
		status string
		target time.Time
		want   string
	}{
		{MilestonePlanned, now.Add(time.Second), MilestonePlanned}, {MilestonePlanned, now, MilestoneOverdue}, {MilestoneInProgress, now.Add(-time.Hour), MilestoneOverdue}, {MilestoneDone, now.Add(-time.Hour), MilestoneDone},
	} {
		if got := EffectiveMilestoneStatus(models.Milestone{Status: tc.status, TargetDate: tc.target}, now); got != tc.want {
			t.Errorf("effective status = %s, want %s", got, tc.want)
		}
	}
	for _, tc := range []struct {
		buyer, workshop bool
		status          string
		ok              bool
	}{{true, true, "in-production", true}, {false, true, "in-production", false}, {true, false, "in-production", false}, {true, true, "delivered", false}} {
		if (ValidateProductionOrder(models.ManufacturingOrder{BuyerConfirmed: tc.buyer, WorkshopConfirmed: tc.workshop, Status: tc.status}) == nil) != tc.ok {
			t.Errorf("order rule: %+v", tc)
		}
	}
}
