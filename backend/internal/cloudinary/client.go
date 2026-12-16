package cloudinary

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.cloudinary.com/v1_1"

type Config struct {
	CloudName  string
	APIKey     string
	APISecret  string
	BaseURL    string
	HTTPClient *http.Client
	Now        func() time.Time
}

type Client struct {
	cloudName  string
	apiKey     string
	apiSecret  string
	baseURL    string
	httpClient *http.Client
	now        func() time.Time
}

type UploadRequest struct {
	PublicID    string
	Filename    string
	ContentType string
	Data        []byte
}

type UploadResult struct {
	PublicID     string
	ResourceType string
	DeliveryType string
	Format       string
	Bytes        int64
}

func New(cfg Config) (*Client, error) {
	cloudName := strings.TrimSpace(cfg.CloudName)
	apiKey := strings.TrimSpace(cfg.APIKey)
	apiSecret := strings.TrimSpace(cfg.APISecret)
	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return nil, errors.New("cloudinary cloud name, API key, and API secret are required")
	}
	if strings.ContainsAny(cloudName, "/?# \t\r\n") {
		return nil, errors.New("invalid cloudinary cloud name")
	}

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	parsedBaseURL, err := url.Parse(baseURL)
	if err != nil || parsedBaseURL.Scheme == "" || parsedBaseURL.Host == "" {
		return nil, errors.New("invalid cloudinary base URL")
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}

	return &Client{
		cloudName:  cloudName,
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		baseURL:    baseURL,
		httpClient: httpClient,
		now:        now,
	}, nil
}

// Upload stores one raw asset with authenticated delivery. The caller owns
// public ID uniqueness; overwrite is disabled so a revision cannot replace
// an earlier asset.
func (c *Client) Upload(ctx context.Context, req UploadRequest) (UploadResult, error) {
	if strings.TrimSpace(req.PublicID) == "" {
		return UploadResult{}, errors.New("cloudinary public ID is required")
	}
	if strings.TrimSpace(req.Filename) == "" {
		return UploadResult{}, errors.New("cloudinary filename is required")
	}
	if len(req.Data) == 0 {
		return UploadResult{}, errors.New("cloudinary upload data is empty")
	}

	timestamp := strconv.FormatInt(c.now().Unix(), 10)
	signedParams := map[string]string{
		"filename_override": req.Filename,
		"overwrite":         "false",
		"public_id":         req.PublicID,
		"timestamp":         timestamp,
		"type":              "authenticated",
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	contentType := strings.TrimSpace(req.ContentType)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	fileHeader := make(textproto.MIMEHeader)
	fileHeader.Set("Content-Disposition", fmt.Sprintf(
		`form-data; name="file"; filename=%q`, req.Filename,
	))
	fileHeader.Set("Content-Type", contentType)
	filePart, err := writer.CreatePart(fileHeader)
	if err != nil {
		return UploadResult{}, fmt.Errorf("create cloudinary upload part: %w", err)
	}
	if _, err := filePart.Write(req.Data); err != nil {
		return UploadResult{}, fmt.Errorf("write cloudinary upload part: %w", err)
	}

	fields := map[string]string{
		"api_key":   c.apiKey,
		"signature": c.sign(signedParams),
	}
	for key, value := range signedParams {
		fields[key] = value
	}
	for _, key := range sortedKeys(fields) {
		if err := writer.WriteField(key, fields[key]); err != nil {
			return UploadResult{}, fmt.Errorf("write cloudinary upload field: %w", err)
		}
	}
	if err := writer.Close(); err != nil {
		return UploadResult{}, fmt.Errorf("close cloudinary upload body: %w", err)
	}

	endpoint := c.endpoint("raw", "upload")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return UploadResult{}, fmt.Errorf("create cloudinary upload request: %w", err)
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	var response struct {
		PublicID     string `json:"public_id"`
		ResourceType string `json:"resource_type"`
		Type         string `json:"type"`
		Format       string `json:"format"`
		Bytes        int64  `json:"bytes"`
	}
	if err := c.doJSON(httpReq, &response); err != nil {
		return UploadResult{}, err
	}

	if response.PublicID != req.PublicID {
		return UploadResult{}, fmt.Errorf(
			"cloudinary returned unexpected public ID %q", response.PublicID,
		)
	}
	if response.ResourceType != "" && response.ResourceType != "raw" {
		return UploadResult{}, fmt.Errorf(
			"cloudinary returned unexpected resource type %q", response.ResourceType,
		)
	}
	if response.Type != "" && response.Type != "authenticated" {
		return UploadResult{}, fmt.Errorf(
			"cloudinary returned unexpected delivery type %q", response.Type,
		)
	}
	if response.Bytes != 0 && response.Bytes != int64(len(req.Data)) {
		return UploadResult{}, fmt.Errorf(
			"cloudinary returned unexpected byte count %d", response.Bytes,
		)
	}

	result := UploadResult{
		PublicID:     response.PublicID,
		ResourceType: response.ResourceType,
		DeliveryType: response.Type,
		Format:       strings.TrimPrefix(strings.ToLower(strings.TrimSpace(response.Format)), "."),
		Bytes:        response.Bytes,
	}
	if result.ResourceType == "" {
		result.ResourceType = "raw"
	}
	if result.DeliveryType == "" {
		result.DeliveryType = "authenticated"
	}
	if result.Bytes == 0 {
		result.Bytes = int64(len(req.Data))
	}
	return result, nil
}

// Destroy removes one authenticated raw asset. It is used only to roll back
// an upload whose database row could not be created.
func (c *Client) Destroy(ctx context.Context, publicID string) error {
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return errors.New("cloudinary public ID is required")
	}

	timestamp := strconv.FormatInt(c.now().Unix(), 10)
	signedParams := map[string]string{
		"public_id": publicID,
		"timestamp": timestamp,
		"type":      "authenticated",
	}
	form := url.Values{}
	for key, value := range signedParams {
		form.Set(key, value)
	}
	form.Set("api_key", c.apiKey)
	form.Set("signature", c.sign(signedParams))

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.endpoint("raw", "destroy"),
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return fmt.Errorf("create cloudinary destroy request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var response struct {
		Result string `json:"result"`
	}
	if err := c.doJSON(httpReq, &response); err != nil {
		return err
	}
	if response.Result != "ok" && response.Result != "not found" {
		return fmt.Errorf("cloudinary destroy returned %q", response.Result)
	}
	return nil
}

// DownloadURL creates Cloudinary's expiring private-download URL for an
// authenticated raw asset. The URL itself is a bearer link until expiry, so
// callers must authorize the user before generating it.
func (c *Client) DownloadURL(publicID, format string, expiresAt time.Time) (string, error) {
	return c.privateURL(publicID, format, expiresAt, true)
}

// ViewURL creates an expiring inline-view URL for an authenticated raw asset.
func (c *Client) ViewURL(publicID, format string, expiresAt time.Time) (string, error) {
	return c.privateURL(publicID, format, expiresAt, false)
}

func (c *Client) privateURL(publicID, format string, expiresAt time.Time, attachment bool) (string, error) {
	publicID = strings.TrimSpace(publicID)
	format = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(format)), ".")
	if publicID == "" {
		return "", errors.New("cloudinary public ID is required")
	}
	if format == "" {
		return "", errors.New("cloudinary format is required")
	}
	if !expiresAt.After(c.now()) {
		return "", errors.New("cloudinary download expiry must be in the future")
	}

	params := map[string]string{
		"attachment": strconv.FormatBool(attachment),
		"expires_at": strconv.FormatInt(expiresAt.Unix(), 10),
		"format":     format,
		"public_id":  publicID,
		"timestamp":  strconv.FormatInt(c.now().Unix(), 10),
		"type":       "authenticated",
	}

	downloadURL, err := url.Parse(c.endpoint("raw", "download"))
	if err != nil {
		return "", fmt.Errorf("parse cloudinary download URL: %w", err)
	}
	query := downloadURL.Query()
	for key, value := range params {
		query.Set(key, value)
	}
	query.Set("api_key", c.apiKey)
	query.Set("signature", c.sign(params))
	downloadURL.RawQuery = query.Encode()
	return downloadURL.String(), nil
}

func (c *Client) endpoint(resourceType, action string) string {
	return fmt.Sprintf(
		"%s/%s/%s/%s",
		c.baseURL,
		url.PathEscape(c.cloudName),
		url.PathEscape(resourceType),
		url.PathEscape(action),
	)
}

func (c *Client) sign(params map[string]string) string {
	keys := sortedKeys(params)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+params[key])
	}
	payload := strings.Join(pairs, "&") + c.apiSecret
	digest := sha1.Sum([]byte(payload))
	return hex.EncodeToString(digest[:])
}

func (c *Client) doJSON(req *http.Request, destination any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cloudinary request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return fmt.Errorf("read cloudinary response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var apiError struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		message := strings.TrimSpace(string(body))
		if json.Unmarshal(body, &apiError) == nil && apiError.Error.Message != "" {
			message = apiError.Error.Message
		}
		if len(message) > 300 {
			message = message[:300]
		}
		return fmt.Errorf("cloudinary returned HTTP %d: %s", resp.StatusCode, message)
	}

	if err := json.Unmarshal(body, destination); err != nil {
		return fmt.Errorf("decode cloudinary response: %w", err)
	}
	return nil
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
