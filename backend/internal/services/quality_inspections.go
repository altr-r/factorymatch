package services

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	QualityIssueOpen        = "open"
	QualityIssueUnderReview = "under-review"
	QualityIssueResolved    = "resolved"
	QualityIssueClosed      = "closed"

	MaxInspectionTextRunes  = 10000
	MaxInspectionIssueRunes = 2000
)

var (
	ErrInspectionInput        = errors.New("checklist, measured results, and issue notes must be valid")
	ErrQualityIssueTransition = errors.New("invalid quality issue status transition")
)

func ValidateInspectionContent(checklist, results, issueNotes string) error {
	checklist = strings.TrimSpace(checklist)
	results = strings.TrimSpace(results)
	issueNotes = strings.TrimSpace(issueNotes)
	if checklist == "" || results == "" ||
		utf8.RuneCountInString(checklist) > MaxInspectionTextRunes ||
		utf8.RuneCountInString(results) > MaxInspectionTextRunes ||
		utf8.RuneCountInString(issueNotes) > MaxInspectionIssueRunes {
		return ErrInspectionInput
	}
	return nil
}

func ValidateQualityIssueTransition(from, to string) error {
	valid := (from == QualityIssueOpen && to == QualityIssueUnderReview) ||
		(from == QualityIssueUnderReview && to == QualityIssueResolved) ||
		(from == QualityIssueResolved && to == QualityIssueClosed)
	if !valid {
		return ErrQualityIssueTransition
	}
	return nil
}
