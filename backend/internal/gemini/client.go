// Package gemini provides server-side access to the Google Gemini API.
package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultModel = "gemini-3.5-flash-lite"

var ErrRateLimited = errors.New("gemini API rate limit reached")

type Client struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// New creates a Gemini API client.
func New(apiKey, model string) *Client {
	apiKey = strings.TrimSpace(apiKey)
	model = strings.TrimSpace(model)

	if apiKey == "" {
		return nil
	}

	if model == "" {
		model = DefaultModel
	}

	return &Client{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// GenerateJSON sends a prompt to Gemini and decodes its response.
func (c *Client) GenerateJSON(
	ctx context.Context,
	prompt string,
	schema map[string]any,
	result any,
) error {
	if c == nil {
		return errors.New("gemini API is not configured")
	}

	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/" +
		url.PathEscape(c.model) + ":generateContent"

	payload := map[string]any{
		"contents": []any{
			map[string]any{
				"role": "user",
				"parts": []any{
					map[string]any{
						"text": prompt,
					},
				},
			},
		},
		"generationConfig": map[string]any{
			"responseMimeType":   "application/json",
			"responseJsonSchema": schema,
			"maxOutputTokens":    4096,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return ErrRateLimited
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"gemini API returned status %d",
			resp.StatusCode,
		)
	}

	var response struct {
		Candidates []struct {
			FinishReason string `json:"finishReason"`
			Content      struct {
				Parts []struct {
					Text    string `json:"text"`
					Thought bool   `json:"thought"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	err = json.NewDecoder(
		io.LimitReader(resp.Body, 2<<20),
	).Decode(&response)

	if err != nil {
		return fmt.Errorf("invalid Gemini API response: %w", err)
	}

	if len(response.Candidates) == 0 {
		return errors.New("gemini returned no response")
	}

	candidate := response.Candidates[0]

	if candidate.FinishReason != "STOP" {
		return errors.New("gemini response was incomplete or blocked")
	}

	var generated strings.Builder

	for _, part := range candidate.Content.Parts {
		if !part.Thought {
			generated.WriteString(part.Text)
		}
	}

	if strings.TrimSpace(generated.String()) == "" {
		return errors.New("gemini returned empty content")
	}

	if err := json.Unmarshal(
		[]byte(generated.String()),
		result,
	); err != nil {
		return fmt.Errorf("invalid generated JSON: %w", err)
	}

	return nil
}
