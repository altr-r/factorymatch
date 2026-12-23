package geocoding

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) (*Client, *[]*http.Request) {
	t.Helper()
	var requests []*http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	client, err := New(Config{BaseURL: server.URL, UserAgent: "FactoryMatch-test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	return client, &requests
}

func TestGeocodeParsesDistrictAndDivision(t *testing.T) {
	client, requests := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"lat":"23.9999","lon":"90.4203","display_name":"Gazipur, Dhaka Division, Bangladesh","address":{"state_district":"Gazipur District","state":"Dhaka Division"}}]`))
	})
	result, err := client.Geocode(context.Background(), "Gazipur, Dhaka")
	if err != nil {
		t.Fatal(err)
	}
	if result.Latitude != 23.9999 || result.Longitude != 90.4203 {
		t.Fatalf("coords = %v,%v", result.Latitude, result.Longitude)
	}
	if result.District != "Gazipur District" || result.Division != "Dhaka Division" {
		t.Fatalf("district/division = %q/%q", result.District, result.Division)
	}
	req := (*requests)[0]
	if req.Header.Get("User-Agent") != "FactoryMatch-test/1.0" {
		t.Fatalf("user agent = %q", req.Header.Get("User-Agent"))
	}
	q := req.URL.Query()
	for key, want := range map[string]string{
		"format": "jsonv2", "addressdetails": "1", "limit": "1",
		"countrycodes": "bd", "accept-language": "en",
	} {
		if q.Get(key) != want {
			t.Fatalf("query %s = %q, want %q", key, q.Get(key), want)
		}
	}
}

func TestGeocodeEmptyResultIsNotFound(t *testing.T) {
	client, _ := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[]`))
	})
	if _, err := client.Geocode(context.Background(), "nowhere xyz"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestGeocodeNon200IsError(t *testing.T) {
	client, _ := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "busy", http.StatusServiceUnavailable)
	})
	_, err := client.Geocode(context.Background(), "Gazipur")
	if err == nil || errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), "503") {
		t.Fatalf("err = %v", err)
	}
}

func TestGeocodePacesCalls(t *testing.T) {
	client, _ := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"lat":"1","lon":"2","address":{}}]`))
	})
	now := time.Unix(0, 0)
	var slept time.Duration
	client.now = func() time.Time { return now }
	client.sleep = func(d time.Duration) { slept += d; now = now.Add(d) }

	if _, err := client.Geocode(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(100 * time.Millisecond)
	if _, err := client.Geocode(context.Background(), "b"); err != nil {
		t.Fatal(err)
	}
	if slept != time.Second {
		t.Fatalf("slept %v, want 1s (1.1s interval minus 0.1s elapsed)", slept)
	}
}
