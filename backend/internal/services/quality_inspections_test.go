package services

import (
	"strings"
	"testing"
)

func TestValidateInspectionContent(t *testing.T) {
	if err := ValidateInspectionContent("Checklist", "Measured results", "Issue note"); err != nil {
		t.Fatalf("valid inspection rejected: %v", err)
	}
	for _, tc := range []struct {
		checklist string
		results   string
		issue     string
	}{
		{"", "Measured results", ""},
		{"Checklist", "", ""},
		{strings.Repeat("a", MaxInspectionTextRunes+1), "Measured results", ""},
		{"Checklist", strings.Repeat("a", MaxInspectionTextRunes+1), ""},
		{"Checklist", "Measured results", strings.Repeat("a", MaxInspectionIssueRunes+1)},
	} {
		if err := ValidateInspectionContent(tc.checklist, tc.results, tc.issue); err == nil {
			t.Errorf("invalid inspection content accepted: %+v", tc)
		}
	}
}

func TestValidateQualityIssueTransition(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		valid    bool
	}{
		{QualityIssueOpen, QualityIssueUnderReview, true},
		{QualityIssueUnderReview, QualityIssueResolved, true},
		{QualityIssueResolved, QualityIssueClosed, true},
		{QualityIssueOpen, QualityIssueResolved, false},
		{QualityIssueClosed, QualityIssueUnderReview, false},
		{"unknown", QualityIssueOpen, false},
	} {
		if (ValidateQualityIssueTransition(tc.from, tc.to) == nil) != tc.valid {
			t.Errorf("transition %s -> %s validity mismatch", tc.from, tc.to)
		}
	}
}
