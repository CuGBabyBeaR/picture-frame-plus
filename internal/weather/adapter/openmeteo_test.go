package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/state"
	"github.com/MateEke/picture-frame/internal/weather"
)

const openMeteoSample = `{
	"latitude": 47.5, "longitude": 19.05,
	"current": {
		"time": "2026-11-28T10:15",
		"temperature_2m": 8.44,
		"relative_humidity_2m": 81,
		"weather_code": 2,
		"is_day": 1
	}
}`

// newTestOpenMeteo builds the adapter against a stub server.
func newTestOpenMeteo(t *testing.T, cfg config.WeatherConfig, body string) (*openMeteo, *string) {
	t.Helper()
	var rawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	fetcher, err := newOpenMeteo(cfg, weather.Deps{Client: srv.Client()})
	if err != nil {
		t.Fatalf("newOpenMeteo: %v", err)
	}
	om, ok := fetcher.(*openMeteo)
	if !ok {
		t.Fatalf("got %T, want *openMeteo", fetcher)
	}
	om.baseURL = srv.URL
	return om, &rawQuery
}

func TestOpenMeteoFetchSuccess(t *testing.T) {
	om, rawQuery := newTestOpenMeteo(t, config.WeatherConfig{Lat: 47.5, Lon: 19.05}, openMeteoSample)

	got, err := om.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 8.44 is rounded to one decimal, like OWM's own precision.
	want := state.WeatherPayload{IconCode: "03d", Temp: 8.4, Humidity: 81}
	if got != want {
		t.Errorf("payload = %+v, want %+v", got, want)
	}

	q, err := url.ParseQuery(*rawQuery)
	if err != nil {
		t.Fatalf("parse query: %v", err)
	}
	checks := map[string]string{
		"latitude":  "47.5",
		"longitude": "19.05",
		"current":   "temperature_2m,relative_humidity_2m,weather_code,is_day",
		"timezone":  "auto",
	}
	for key, want := range checks {
		if q.Get(key) != want {
			t.Errorf("query %s = %q, want %q", key, q.Get(key), want)
		}
	}
	if q.Has("temperature_unit") {
		t.Error("metric requests must not ask for a temperature unit")
	}
}

func TestOpenMeteoNightIcon(t *testing.T) {
	body := `{"current":{"temperature_2m":3,"relative_humidity_2m":90,"weather_code":0,"is_day":0}}`
	om, _ := newTestOpenMeteo(t, config.WeatherConfig{Lat: 1, Lon: 2}, body)

	got, err := om.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.IconCode != "01n" {
		t.Errorf("icon = %q, want 01n", got.IconCode)
	}
}

func TestOpenMeteoUnits(t *testing.T) {
	cases := []struct {
		units    string
		wantFahr bool
		wantTemp float64
	}{
		{"metric", false, 8.4},
		{"imperial", true, 8.4}, // the stub returns Celsius; only the request changes
		{"standard", false, 281.6},
		{"", false, 8.4},
	}
	for _, tc := range cases {
		t.Run(tc.units, func(t *testing.T) {
			om, rawQuery := newTestOpenMeteo(t, config.WeatherConfig{Lat: 1, Lon: 2, Units: tc.units}, openMeteoSample)
			got, err := om.Fetch(context.Background())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Temp != tc.wantTemp {
				t.Errorf("temp = %v, want %v", got.Temp, tc.wantTemp)
			}
			q, _ := url.ParseQuery(*rawQuery)
			if got := q.Get("temperature_unit") == "fahrenheit"; got != tc.wantFahr {
				t.Errorf("temperature_unit=fahrenheit is %v, want %v", got, tc.wantFahr)
			}
		})
	}
}

func TestOpenMeteoRequiresLocation(t *testing.T) {
	_, err := newOpenMeteo(config.WeatherConfig{}, weather.Deps{})
	if err == nil || !strings.Contains(err.Error(), "lat/lon") {
		t.Errorf("error %v should explain that coordinates are required", err)
	}
}

func TestOpenMeteoNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":true,"reason":"Latitude must be in range"}`))
	}))
	defer srv.Close()

	om, err := newOpenMeteo(config.WeatherConfig{Lat: 1, Lon: 2}, weather.Deps{Client: srv.Client()})
	if err != nil {
		t.Fatalf("newOpenMeteo: %v", err)
	}
	om.(*openMeteo).baseURL = srv.URL

	if _, err := om.Fetch(context.Background()); err == nil {
		t.Fatal("expected an error for a 400 response")
	} else if !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "reason") {
		t.Errorf("error %q should carry the status and the provider's reason", err)
	}
}
