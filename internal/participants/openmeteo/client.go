// Package openmeteo is a bounded, read-only integration with the public
// Open-Meteo forecast API. Locations are an enum: callers cannot provide a
// URL, coordinates, or an arbitrary host, so this adapter cannot become an
// SSRF proxy and the public demo never transmits a visitor's precise location.
package openmeteo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	endpoint    = "https://api.open-meteo.com/v1/forecast"
	maxAttempts = 2
	maxBody     = 64 << 10
)

// City is a fixed public-demo location. No visitor-entered coordinates are
// sent to the provider.
type City struct {
	ID        string
	Name      string
	Latitude  float64
	Longitude float64
}

var cities = map[string]City{
	"singapore": {ID: "singapore", Name: "Singapore", Latitude: 1.29, Longitude: 103.85},
	"london":    {ID: "london", Name: "London", Latitude: 51.51, Longitude: -0.13},
	"tokyo":     {ID: "tokyo", Name: "Tokyo", Latitude: 35.68, Longitude: 139.69},
	"helsinki":  {ID: "helsinki", Name: "Helsinki", Latitude: 60.17, Longitude: 24.94},
}

// CityByID resolves a supported, non-user-defined location.
func CityByID(id string) (City, bool) { c, ok := cities[id]; return c, ok }

// Forecast is the small, stable subset the workflow needs to persist.
type Forecast struct {
	City          string    `json:"city"`
	ObservedAt    time.Time `json:"observed_at"`
	TemperatureC  float64   `json:"temperature_c"`
	Precipitation float64   `json:"precipitation_mm"`
	WeatherCode   int       `json:"weather_code"`
	Timezone      string    `json:"timezone"`
	Provider      string    `json:"provider"`
	Attribution   string    `json:"attribution"`
}

// Client owns an HTTP client with a firm request timeout. The client field is
// injectable so tests can exercise retries without internet access.
type Client struct{ http *http.Client }

func NewClient() *Client {
	return NewClientWithHTTP(&http.Client{Timeout: 2 * time.Second})
}

func NewClientWithHTTP(h *http.Client) *Client {
	if h == nil {
		h = &http.Client{Timeout: 2 * time.Second}
	}
	base := *h
	base.Timeout = 2 * time.Second
	base.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || req.URL.Host != "api.open-meteo.com" || len(via) > 1 {
			return http.ErrUseLastResponse
		}
		return nil
	}
	return &Client{http: &base}
}

// Get returns a current observation, retrying network errors and provider
// throttling/server errors once. Permanent errors are not retried.
func (c *Client) Get(ctx context.Context, city City) (Forecast, int, error) {
	var last error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		forecast, retryable, err := c.fetch(ctx, city)
		if err == nil {
			return forecast, attempt, nil
		}
		last = err
		if ctx.Err() != nil {
			return Forecast{}, attempt, ctx.Err()
		}
		if !retryable || attempt == maxAttempts {
			return Forecast{}, attempt, err
		}
		timer := time.NewTimer(time.Duration(attempt) * 100 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return Forecast{}, attempt, ctx.Err()
		case <-timer.C:
		}
	}
	return Forecast{}, maxAttempts, last
}

func (c *Client) fetch(ctx context.Context, city City) (Forecast, bool, error) {
	if city.ID == "" || city.Name == "" {
		return Forecast{}, false, errors.New("openmeteo: a fixed city is required")
	}
	u, _ := url.Parse(endpoint)
	q := u.Query()
	q.Set("latitude", strconv.FormatFloat(city.Latitude, 'f', 2, 64))
	q.Set("longitude", strconv.FormatFloat(city.Longitude, 'f', 2, 64))
	q.Set("current", "temperature_2m,precipitation,weather_code")
	q.Set("timezone", "auto")
	q.Set("forecast_days", "1")
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Forecast{}, false, fmt.Errorf("openmeteo: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Rellia-Workflow-Demo/1.0")
	resp, err := c.http.Do(req)
	if err != nil {
		return Forecast{}, true, fmt.Errorf("openmeteo: provider request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return Forecast{}, true, fmt.Errorf("openmeteo: provider returned %d", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Forecast{}, false, fmt.Errorf("openmeteo: provider returned %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return Forecast{}, true, fmt.Errorf("openmeteo: read response: %w", err)
	}
	if len(body) > maxBody {
		return Forecast{}, false, errors.New("openmeteo: provider response exceeded size limit")
	}
	var payload struct {
		Timezone string `json:"timezone"`
		Current  struct {
			Time          string  `json:"time"`
			Temperature   float64 `json:"temperature_2m"`
			Precipitation float64 `json:"precipitation"`
			WeatherCode   int     `json:"weather_code"`
		} `json:"current"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return Forecast{}, false, fmt.Errorf("openmeteo: invalid response: %w", err)
	}
	location, err := time.LoadLocation(payload.Timezone)
	if err != nil {
		return Forecast{}, false, errors.New("openmeteo: response omitted a supported timezone")
	}
	observedAt, err := time.ParseInLocation("2006-01-02T15:04", payload.Current.Time, location)
	if err != nil {
		return Forecast{}, false, errors.New("openmeteo: response omitted a valid current observation")
	}
	return Forecast{
		City: city.Name, ObservedAt: observedAt.UTC(),
		TemperatureC: payload.Current.Temperature, Precipitation: payload.Current.Precipitation,
		WeatherCode: payload.Current.WeatherCode, Timezone: payload.Timezone,
		Provider: "Open-Meteo", Attribution: "https://open-meteo.com/",
	}, false, nil
}
