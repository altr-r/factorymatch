package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// AwardEmail contains only the information needed for a recipient's own outcome.
type AwardEmail struct {
	AwardID        uint
	AwardCreatedAt time.Time
	RFQID          uint
	UserID         uint
	Email          string
	Selected       bool
}

type AwardMailer interface {
	SendAward(context.Context, AwardEmail) (string, error)
	SendPasswordReset(context.Context, string, string) (string, error)
}

type ResendMailer struct {
	apiKey, from, testTo, endpoint string
	client                         *http.Client
}

func NewResendMailer(key, from, testTo string) *ResendMailer {
	return &ResendMailer{apiKey: key, from: from, testTo: testTo, endpoint: "https://api.resend.com/emails", client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (m *ResendMailer) SendAward(ctx context.Context, email AwardEmail) (string, error) {
	to := email.Email
	subject := fmt.Sprintf("FactoryMatch: RFQ #%d outcome", email.RFQID)
	text := fmt.Sprintf("Your quotation for RFQ #%d was not selected. Thank you for participating. Sign in to FactoryMatch to view your outcome.", email.RFQID)
	if email.Selected {
		subject = fmt.Sprintf("FactoryMatch: RFQ #%d — quotation selected", email.RFQID)
		text = fmt.Sprintf("Your quotation for RFQ #%d was selected. Sign in to FactoryMatch to view the award details.", email.RFQID)
	}
	if m.testTo != "" {
		to = m.testTo
		subject = "[LOCAL TEST] " + subject
	}
	payload := struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
	}{m.from, []string{to}, subject, text}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")
	// A recipient may have several quotation versions or workshops. The key is per award/user.
	req.Header.Set("Idempotency-Key", fmt.Sprintf("factorymatch-award-%d-%d-%d", email.AwardID, email.UserID, email.AwardCreatedAt.UnixNano()))
	if m.testTo != "" {
		req.Header.Set("Idempotency-Key", fmt.Sprintf("factorymatch-local-award-%d-%d-%d", email.AwardID, email.UserID, email.AwardCreatedAt.UnixNano()))
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return "", errors.New("email request failed or timed out; delivery unknown")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("email provider returned HTTP %d", resp.StatusCode)
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&result); err != nil || result.ID == "" {
		return "", errors.New("email provider response has no message ID; delivery unknown")
	}
	return result.ID, nil
}

func (m *ResendMailer) SendPasswordReset(ctx context.Context, email, resetURL string) (string, error) {
	to := email
	subject := "FactoryMatch: reset your password"
	text := "Use this link within 30 minutes to reset your FactoryMatch password:\n\n" + resetURL + "\n\nIf you did not request this, ignore this email."
	if m.testTo != "" {
		to = m.testTo
		subject = "[LOCAL TEST] " + subject
	}
	payload := struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
	}{m.from, []string{to}, subject, text}
	body, err := json.Marshal(payload)
	if err != nil { return "", err }
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(body))
	if err != nil { return "", err }
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.client.Do(req)
	if err != nil { return "", errors.New("email request failed or timed out; delivery unknown") }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 { return "", fmt.Errorf("email provider returned HTTP %d", resp.StatusCode) }
	var result struct { ID string `json:"id"` }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&result); err != nil || result.ID == "" {
		return "", errors.New("email provider response has no message ID; delivery unknown")
	}
	return result.ID, nil
}
