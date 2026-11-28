package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/state"
	"github.com/MateEke/picture-frame/internal/weather"
)

const qweatherSample = `{
	"code": "200",
	"updateTime": "2026-11-28T10:35+08:00",
	"now": {"obsTime": "2026-11-28T10:30+08:00", "temp": "8.5", "humidity": "48", "icon": "104", "text": "阴"}
}`

// captureRequest records what the adapter actually sent.
type captureRequest struct {
	path   string
	query  map[string]string
	header http.Header
}

// newTestQWeather builds the adapter against a stub server.
func newTestQWeather(t *testing.T, cfg config.WeatherConfig, body string) (*qweather, *captureRequest) {
	t.Helper()
	cap := &captureRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cap.path = r.URL.Path
		cap.query = map[string]string{}
		for k, v := range r.URL.Query() {
			cap.query[k] = v[0]
		}
		cap.header = r.Header.Clone()
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	fetcher, err := newQWeather(cfg, weather.Deps{Client: srv.Client()})
	if err != nil {
		t.Fatalf("newQWeather: %v", err)
	}
	q := fetcher.(*qweather)
	q.baseURL = srv.URL + qweatherNowPath
	return q, cap
}

func TestQWeatherFetchSuccess(t *testing.T) {
	q, cap := newTestQWeather(t, config.WeatherConfig{
		Host: "abc.re.qweatherapi.com", APIKey: "secret", Lat: 39.9, Lon: 116.4,
	}, qweatherSample)

	got, err := q.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := state.WeatherPayload{IconCode: "04d", Temp: 8.5, Humidity: 48}
	if got != want {
		t.Errorf("payload = %+v, want %+v", got, want)
	}

	if cap.path != "/v7/weather/now" {
		t.Errorf("path = %q, want /v7/weather/now", cap.path)
	}
	// QWeather wants longitude first.
	if cap.query["location"] != "116.4,39.9" {
		t.Errorf("location = %q, want 116.4,39.9", cap.query["location"])
	}
	if got := cap.header.Get("X-QW-Api-Key"); got != "secret" {
		t.Errorf("X-QW-Api-Key = %q, want secret", got)
	}
}

// Users paste the host with or without a scheme and often with a trailing slash;
// all forms must produce the same endpoint.
func TestNormalizeHost(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"abc.re.qweatherapi.com", "abc.re.qweatherapi.com"},
		{"https://abc.re.qweatherapi.com", "abc.re.qweatherapi.com"},
		{"https://abc.re.qweatherapi.com/", "abc.re.qweatherapi.com"},
		{"http://abc.re.qweatherapi.com/", "abc.re.qweatherapi.com"},
		{"  abc.re.qweatherapi.com  ", "abc.re.qweatherapi.com"},
	}
	for _, tc := range cases {
		got, err := normalizeHost(tc.in)
		if err != nil {
			t.Errorf("normalizeHost(%q): unexpected error %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("normalizeHost(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if _, err := normalizeHost("   "); err == nil {
		t.Error("expected an error for a blank host")
	}
}

func TestQWeatherUnits(t *testing.T) {
	cases := []struct {
		units string
		want  float64
	}{
		{"metric", 8.5},
		{"", 8.5},
		{"imperial", 47.3},  // 8.5C -> 47.3F
		{"standard", 281.7}, // 8.5C -> 281.65K, rounded
	}
	for _, tc := range cases {
		t.Run(tc.units, func(t *testing.T) {
			q, _ := newTestQWeather(t, config.WeatherConfig{
				Host: "h", APIKey: "k", Lat: 1, Lon: 2, Units: tc.units,
			}, qweatherSample)
			got, err := q.Fetch(context.Background())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Temp != tc.want {
				t.Errorf("temp = %v, want %v", got.Temp, tc.want)
			}
		})
	}
}

func TestQWeatherIconFallsBackToText(t *testing.T) {
	// No usable icon code: the Chinese condition word must still produce an icon.
	body := `{"code":"200","now":{"temp":"3","humidity":"80","icon":"","text":"小雨"}}`
	q, _ := newTestQWeather(t, config.WeatherConfig{Host: "h", APIKey: "k", Lat: 1, Lon: 2}, body)

	got, err := q.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.IconCode != "10d" {
		t.Errorf("icon = %q, want 10d", got.IconCode)
	}
}

func TestQWeatherErrorCode(t *testing.T) {
	body := `{"code":"401"}`
	q, _ := newTestQWeather(t, config.WeatherConfig{Host: "h", APIKey: "bad", Lat: 1, Lon: 2}, body)

	_, err := q.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "host and api key") {
		t.Errorf("error %q should name the code and the likely cause", err)
	}
}

func TestQWeatherUnknownCode(t *testing.T) {
	q, _ := newTestQWeather(t, config.WeatherConfig{Host: "h", APIKey: "k", Lat: 1, Lon: 2}, `{"code":"418"}`)

	_, err := q.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "418") {
		t.Errorf("error %v should carry the unexpected code", err)
	}
}

func TestQWeatherMissingTemperature(t *testing.T) {
	q, _ := newTestQWeather(t, config.WeatherConfig{Host: "h", APIKey: "k", Lat: 1, Lon: 2}, `{"code":"200","now":{"humidity":"48"}}`)

	if _, err := q.Fetch(context.Background()); err == nil {
		t.Fatal("expected an error when temp is absent")
	}
}

func TestQWeatherHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	fetcher, err := newQWeather(config.WeatherConfig{Host: "h", APIKey: "k", Lat: 1, Lon: 2},
		weather.Deps{Client: srv.Client()})
	if err != nil {
		t.Fatalf("newQWeather: %v", err)
	}
	q := fetcher.(*qweather)
	q.baseURL = srv.URL

	if _, err := q.Fetch(context.Background()); err == nil || !strings.Contains(err.Error(), "502") {
		t.Errorf("error %v should carry the HTTP status", err)
	}
}

func TestQWeatherFactoryValidation(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.WeatherConfig
		want string
	}{
		{"no host", config.WeatherConfig{APIKey: "k", Lat: 1, Lon: 2}, "host required"},
		{"no key", config.WeatherConfig{Host: "h", Lat: 1, Lon: 2}, "api_key required"},
		{"no location", config.WeatherConfig{Host: "h", APIKey: "k"}, "lat/lon required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newQWeather(tc.cfg, weather.Deps{})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v should mention %q", err, tc.want)
			}
		})
	}
}
