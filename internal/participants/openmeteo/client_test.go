package openmeteo

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestGetRetriesServerFailureOnceAndParsesForecast(t *testing.T) {
	var calls atomic.Int32
	h := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Host != "api.open-meteo.com" {
			t.Fatalf("unexpected provider destination %s", r.URL)
		}
		if r.URL.Query().Get("latitude") != "1.29" || r.URL.Query().Get("longitude") != "103.85" {
			t.Fatalf("unexpected fixed location query: %s", r.URL.RawQuery)
		}
		if n := calls.Add(1); n == 1 {
			return response(http.StatusServiceUnavailable, `{}`), nil
		}
		return response(http.StatusOK, `{"timezone":"Asia/Singapore","current":{"time":"2026-12-02T18:00","temperature_2m":29.5,"precipitation":0.2,"weather_code":2}}`), nil
	})}
	c := NewClientWithHTTP(h)
	city, _ := CityByID("singapore")
	got, attempts, err := c.Get(context.Background(), city)
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || attempts != 2 {
		t.Fatalf("calls=%d attempts=%d; want 2 each", calls.Load(), attempts)
	}
	if got.City != "Singapore" || got.TemperatureC != 29.5 || got.WeatherCode != 2 || got.Provider != "Open-Meteo" {
		t.Fatalf("unexpected forecast: %+v", got)
	}
}

func TestGetDoesNotRetryPermanentClientError(t *testing.T) {
	var calls atomic.Int32
	c := NewClientWithHTTP(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return response(http.StatusBadRequest, `{}`), nil
	})})
	city, _ := CityByID("london")
	_, attempts, err := c.Get(context.Background(), city)
	if err == nil || attempts != 1 || calls.Load() != 1 {
		t.Fatalf("err=%v attempts=%d calls=%d; want one permanent failure", err, attempts, calls.Load())
	}
}

func TestGetStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	c := NewClientWithHTTP(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		cancel()
		return nil, errors.New("connection reset")
	})})
	city, _ := CityByID("tokyo")
	_, attempts, err := c.Get(ctx, city)
	if !errors.Is(err, context.Canceled) || attempts != 1 {
		t.Fatalf("err=%v attempts=%d; want cancellation after first call", err, attempts)
	}
}

func TestCityByIDRejectsCallerSuppliedLocations(t *testing.T) {
	if _, ok := CityByID("https://example.invalid"); ok {
		t.Fatal("arbitrary input was accepted as a location")
	}
}
