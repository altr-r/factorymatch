package steadfast

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://portal.packzy.com/api/v1"

type Config struct {
	BaseURL    string
	APIKey     string
	SecretKey  string
	HTTPClient *http.Client
}

type Client struct {
	baseURL    string
	apiKey     string
	secretKey  string
	httpClient *http.Client
}

type CreateOrderRequest struct {
	Invoice          string  `json:"invoice"`
	RecipientName    string  `json:"recipient_name"`
	RecipientPhone   string  `json:"recipient_phone"`
	RecipientAddress string  `json:"recipient_address"`
	CODAmount        float64 `json:"cod_amount"`
	Note             string  `json:"note,omitempty"`
}

type CreateOrderResult struct {
	ConsignmentID *uint64
	TrackingCode  string
	Status        string
	Invoice       string
	RawMessage    string
}

type StatusResult struct {
	ConsignmentID   *uint64
	TrackingCode    string
	Status          string
	TrackingMessage string
	UpdatedAt       *time.Time
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Steadfast returned HTTP %d: %s", e.StatusCode, e.Message)
}

func New(cfg Config) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{
		baseURL:    baseURL,
		apiKey:     strings.TrimSpace(cfg.APIKey),
		secretKey:  strings.TrimSpace(cfg.SecretKey),
		httpClient: httpClient,
	}
}

func (c *Client) Configured() bool {
	return c.apiKey != "" && c.secretKey != ""
}

func (c *Client) CreateOrder(ctx context.Context, req CreateOrderRequest) (CreateOrderResult, error) {
	if !c.Configured() {
		return CreateOrderResult{}, errors.New("Steadfast credentials are not configured")
	}
	body, err := json.Marshal(req)
	if err != nil {
		return CreateOrderResult{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/create_order", bytes.NewReader(body))
	if err != nil {
		return CreateOrderResult{}, err
	}
	c.setHeaders(httpReq)

	var envelope map[string]any
	status, err := c.do(httpReq, &envelope)
	if err != nil {
		return CreateOrderResult{}, err
	}
	if status < 200 || status >= 300 {
		return CreateOrderResult{}, &APIError{StatusCode: status, Message: responseMessage(envelope)}
	}

	raw, _ := json.Marshal(envelope)
	result := CreateOrderResult{
		TrackingCode: stringValue(envelope, "tracking_code", "tracking", "trackingCode"),
		Invoice:      req.Invoice,
		Status:       stringValue(envelope, "status", "parcel_status"),
		RawMessage:   responseMessage(envelope),
	}
	if consignment, ok := envelope["consignment"].(map[string]any); ok {
		if value := stringValue(consignment, "tracking_code", "tracking", "trackingCode"); value != "" {
			result.TrackingCode = value
		}
		if value := stringValue(consignment, "status", "parcel_status"); value != "" {
			result.Status = value
		}
		if value := nestedUint64(consignment, "consignment_id", "consignmentId"); value != nil {
			result.ConsignmentID = value
		}
		if value := stringValue(consignment, "invoice"); value != "" {
			result.Invoice = value
		} else {
			result.Invoice = req.Invoice
		}
	}
	result.ConsignmentID = nestedUint64(envelope,
		"consignment_id", "consignment", "consignmentId", "parcel")
	if result.ConsignmentID == nil {
		result.ConsignmentID = findUint64(envelope)
	}
	if len(raw) == 0 {
		return CreateOrderResult{}, errors.New("Steadfast returned an empty response")
	}
	return result, nil
}

func (c *Client) StatusByInvoice(ctx context.Context, invoice string) (StatusResult, error) {
	if !c.Configured() {
		return StatusResult{}, errors.New("Steadfast credentials are not configured")
	}
	endpoint := c.baseURL + "/status_by_invoice/" + url.PathEscape(invoice)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return StatusResult{}, err
	}
	c.setHeaders(httpReq)
	var envelope map[string]any
	status, err := c.do(httpReq, &envelope)
	if err != nil {
		return StatusResult{}, err
	}
	if status < 200 || status >= 300 {
		return StatusResult{}, &APIError{StatusCode: status, Message: responseMessage(envelope)}
	}
	result := StatusResult{
		ConsignmentID:   nestedUint64(envelope, "consignment_id", "consignment", "consignmentId", "parcel"),
		TrackingCode:    stringValue(envelope, "tracking_code", "tracking", "trackingCode"),
		Status:          stringValue(envelope, "status", "delivery_status", "parcel_status"),
		TrackingMessage: stringValue(envelope, "tracking_message", "message", "status_message"),
	}
	if result.ConsignmentID == nil {
		result.ConsignmentID = findUint64(envelope)
	}
	if value := stringValue(envelope, "updated_at", "updatedAt"); value != "" {
		for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339} {
			if parsed, err := time.Parse(layout, value); err == nil {
				result.UpdatedAt = &parsed
				break
			}
		}
	}
	return result, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Api-Key", c.apiKey)
	req.Header.Set("Secret-Key", c.secretKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
}

func (c *Client) do(req *http.Request, destination any) (int, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("Steadfast request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return resp.StatusCode, fmt.Errorf("read Steadfast response: %w", err)
	}
	if len(body) > 0 {
		if err := json.Unmarshal(body, destination); err != nil {
			if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
				return resp.StatusCode, fmt.Errorf("decode Steadfast response: %w", err)
			}
			if envelope, ok := destination.(*map[string]any); ok {
				*envelope = map[string]any{
					"_raw": strings.TrimSpace(string(body)),
				}
			}
		}
	}
	return resp.StatusCode, nil
}

func responseMessage(value map[string]any) string {
	if raw := strings.TrimSpace(stringValue(value, "_raw")); raw != "" {
		if len(raw) > 300 {
			return raw[:300]
		}
		return raw
	}
	if message := stringValue(value, "message", "error", "status"); message != "" {
		if len(message) > 300 {
			return message[:300]
		}
		return message
	}
	encoded, _ := json.Marshal(value)
	message := strings.TrimSpace(string(encoded))
	if len(message) > 300 {
		message = message[:300]
	}
	return message
}

func stringValue(value map[string]any, keys ...string) string {
	for _, key := range keys {
		if direct, ok := value[key]; ok {
			switch typed := direct.(type) {
			case string:
				return strings.TrimSpace(typed)
			case float64:
				return strconv.FormatFloat(typed, 'f', -1, 64)
			}
		}
	}
	if nested, ok := value["data"].(map[string]any); ok {
		return stringValue(nested, keys...)
	}
	if nested, ok := value["consignment"].(map[string]any); ok {
		return stringValue(nested, keys...)
	}
	return ""
}

func nestedUint64(value map[string]any, keys ...string) *uint64 {
	for _, key := range keys {
		if direct, ok := value[key]; ok {
			if id, ok := parseUint64(direct); ok {
				return &id
			}
		}
	}
	for _, containerKey := range []string{"data", "consignment", "parcel"} {
		if nested, ok := value[containerKey].(map[string]any); ok {
			if id := nestedUint64(nested, keys...); id != nil {
				return id
			}
		}
	}
	return nil
}

func findUint64(value map[string]any) *uint64 {
	for _, containerKey := range []string{"data", "consignment", "parcel"} {
		if nested, ok := value[containerKey].(map[string]any); ok {
			for key, direct := range nested {
				if strings.Contains(strings.ToLower(key), "consignment") {
					if id, ok := parseUint64(direct); ok {
						return &id
					}
				}
			}
		}
	}
	return nil
}

func parseUint64(value any) (uint64, bool) {
	switch typed := value.(type) {
	case float64:
		if typed >= 0 && typed == float64(uint64(typed)) {
			return uint64(typed), true
		}
	case string:
		id, err := strconv.ParseUint(strings.TrimSpace(typed), 10, 64)
		return id, err == nil
	case json.Number:
		id, err := strconv.ParseUint(typed.String(), 10, 64)
		return id, err == nil
	}
	return 0, false
}
