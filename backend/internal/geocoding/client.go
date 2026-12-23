// Package geocoding is the 1.2 external-API client: it turns a workshop
// address into coordinates plus structured district/division via the
// Nominatim (OpenStreetMap) search API, server-side only.
//
// Policy (operations.osmfoundation.org/policies/nominatim): at most
// 1 request/second for the whole app, an identifying User-Agent, results
// cached (callers store them, geocoding happens at save time only, never
// on read), no autocomplete, and the provider must be switchable by
// configuration — hence BaseURL/UserAgent come from backend/.env.
package geocoding

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL   = "https://nominatim.openstreetmap.org"
	DefaultUserAgent = "FactoryMatch/1.0 (CSE471 course project; contact: admin@factorymatch.local)"

	// minInterval paces calls inside the client so no caller can break
	// the public server's 1 req/s limit.
	minInterval = 1100 * time.Millisecond
)

// ErrNotFound means the provider answered but matched nothing. Callers
// fail soft on any error; this only distinguishes "no such place" from
// "provider down" for logging.
var ErrNotFound = errors.New("geocoding: no result for address")

type Config struct {
	BaseURL    string
	UserAgent  string
	HTTPClient *http.Client
	Now        func() time.Time
	Sleep      func(time.Duration)
}

type Result struct {
	Latitude    float64
	Longitude   float64
	District    string
	Division    string
	DisplayName string
}

type Client struct {
	baseURL    string
	userAgent  string
	httpClient *http.Client
	now        func() time.Time
	sleep      func(time.Duration)

	mu       sync.Mutex
	lastCall time.Time
}

func New(cfg Config) (*Client, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("invalid geocoding base URL")
	}
	userAgent := strings.TrimSpace(cfg.UserAgent)
	if userAgent == "" {
		userAgent = DefaultUserAgent
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	sleep := cfg.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	return &Client{
		baseURL:    baseURL,
		userAgent:  userAgent,
		httpClient: httpClient,
		now:        now,
		sleep:      sleep,
	}, nil
}

// pace blocks until at least minInterval has passed since the previous
// call, then stamps this call. The mutex is held across the wait so
// concurrent saves queue instead of bursting.
func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.lastCall.IsZero() {
		if wait := minInterval - c.now().Sub(c.lastCall); wait > 0 {
			c.sleep(wait)
		}
	}
	c.lastCall = c.now()
}

// Geocode resolves one Bangladesh address. accept-language=en is required:
// without it Nominatim returns Bengali address fields for BD results.
// District comes from address.state_district and Division from
// address.state, verified against Tejgaon/Gazipur/Narayanganj/Chattogram.
func (c *Client) Geocode(ctx context.Context, address string) (Result, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return Result{}, ErrNotFound
	}
	query := url.Values{
		"q":               {address},
		"format":          {"jsonv2"},
		"addressdetails":  {"1"},
		"limit":           {"1"},
		"countrycodes":    {"bd"},
		"accept-language": {"en"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+"/search?"+query.Encode(), nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	c.pace()
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("geocoding request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("geocoding: provider returned %s", resp.Status)
	}

	var results []struct {
		Lat         string `json:"lat"`
		Lon         string `json:"lon"`
		DisplayName string `json:"display_name"`
		Address     struct {
			StateDistrict string `json:"state_district"`
			County        string `json:"county"`
			State         string `json:"state"`
		} `json:"address"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return Result{}, fmt.Errorf("geocoding decode: %w", err)
	}
	if len(results) == 0 {
		return Result{}, ErrNotFound
	}
	lat, err := strconv.ParseFloat(results[0].Lat, 64)
	if err != nil {
		return Result{}, fmt.Errorf("geocoding latitude: %w", err)
	}
	lng, err := strconv.ParseFloat(results[0].Lon, 64)
	if err != nil {
		return Result{}, fmt.Errorf("geocoding longitude: %w", err)
	}
	district := strings.TrimSpace(results[0].Address.StateDistrict)
	if district == "" {
		district = strings.TrimSpace(results[0].Address.County)
	}
	return Result{
		Latitude:    lat,
		Longitude:   lng,
		District:    district,
		Division:    strings.TrimSpace(results[0].Address.State),
		DisplayName: results[0].DisplayName,
	}, nil
}
