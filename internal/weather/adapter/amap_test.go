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

const amapSample = `{
	"status": "1", "count": "1", "info": "OK", "infocode": "10000",
	"lives": [{
		"province": "北京", "citycode": "110000", "city": "北京市", "adcode": "110000",
		"weather": "阴", "temperature": "8", "temperature_float": "8.5",
		"humidity": "48", "humidity_float": "48.0", "reporttime": "2026-11-28 10:00:00"
	}]
}`

// newTestAmap builds the adapter against a stub server.
func newTestAmap(t *testing.T, cfg config.WeatherConfig, body string) (*amap, *map[string]string) {
	t.Helper()
	query := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range r.URL.Query() {
			query[k] = v[0]
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	fetcher, err := newAmap(cfg, weather.Deps{Client: srv.Client()})
	if err != nil {
		t.Fatalf("newAmap: %v", err)
	}
	a := fetcher.(*amap)
	a.baseURL = srv.URL
	return a, &query
}

func TestAmapFetchSuccess(t *testing.T) {
	a, query := newTestAmap(t, config.WeatherConfig{APIKey: "secret", Adcode: "110000"}, amapSample)

	got, err := a.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 阴 -> overcast; the float variant keeps the decimal the integer field drops.
	want := state.WeatherPayload{IconCode: "04d", Temp: 8.5, Humidity: 48}
	if got != want {
		t.Errorf("payload = %+v, want %+v", got, want)
	}
	if (*query)["city"] != "110000" || (*query)["extensions"] != "base" || (*query)["key"] != "secret" {
		t.Errorf("query = %v, want city/extensions/key", *query)
	}
}

func TestAmapFallsBackToIntegerFields(t *testing.T) {
	body := `{"status":"1","infocode":"10000","lives":[{"weather":"晴","temperature":"9","humidity":"51"}]}`
	a, _ := newTestAmap(t, config.WeatherConfig{APIKey: "k", Adcode: "110000"}, body)

	got, err := a.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Temp != 9 || got.Humidity != 51 || got.IconCode != "01d" {
		t.Errorf("payload = %+v, want 01d/9/51", got)
	}
}

func TestAmapUnits(t *testing.T) {
	a, _ := newTestAmap(t, config.WeatherConfig{APIKey: "k", Adcode: "110000", Units: "imperial"}, amapSample)

	got, err := a.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Temp != 47.3 { // 8.5C -> 47.3F
		t.Errorf("temp = %v, want 47.3", got.Temp)
	}
}

func TestAmapWrongKeyType(t *testing.T) {
	body := `{"status":"0","info":"INVALID_USER_KEY","infocode":"10009"}`
	a, _ := newTestAmap(t, config.WeatherConfig{APIKey: "js-key", Adcode: "110000"}, body)

	_, err := a.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "10009") || !strings.Contains(err.Error(), "Web service") {
		t.Errorf("error %q should explain the key-type mismatch", err)
	}
}

func TestAmapUnknownInfocodeKeepsProviderInfo(t *testing.T) {
	body := `{"status":"0","info":"UNKNOWN_ERROR","infocode":"99999"}`
	a, _ := newTestAmap(t, config.WeatherConfig{APIKey: "k", Adcode: "110000"}, body)

	_, err := a.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "UNKNOWN_ERROR") {
		t.Errorf("error %v should keep the provider's info text", err)
	}
}

func TestAmapEmptyLives(t *testing.T) {
	a, _ := newTestAmap(t, config.WeatherConfig{APIKey: "k", Adcode: "999999"}, `{"status":"1","infocode":"10000","lives":[]}`)

	if _, err := a.Fetch(context.Background()); err == nil {
		t.Fatal("expected an error when lives is empty")
	}
}

func TestAmapUnmappedConditionFallsBackToClear(t *testing.T) {
	body := `{"status":"1","infocode":"10000","lives":[{"weather":"零星飘絮","temperature":"5","humidity":"40"}]}`
	a, _ := newTestAmap(t, config.WeatherConfig{APIKey: "k", Adcode: "110000"}, body)

	got, err := a.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.IconCode != "01d" {
		t.Errorf("icon = %q, want the clear-sky fallback 01d", got.IconCode)
	}
}

func TestAmapMissingTemperature(t *testing.T) {
	body := `{"status":"1","infocode":"10000","lives":[{"weather":"晴","humidity":"40"}]}`
	a, _ := newTestAmap(t, config.WeatherConfig{APIKey: "k", Adcode: "110000"}, body)

	if _, err := a.Fetch(context.Background()); err == nil {
		t.Fatal("expected an error when temperature is absent")
	}
}

// newTestAmapRouted builds the adapter against a stub that answers both the
// geocode and the weather endpoint, recording the order so a test can assert
// which request actually happened.
func newTestAmapRouted(t *testing.T, cfg config.WeatherConfig, geocodeBody, weatherBody string) (*amap, *[]string) {
	t.Helper()
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path+"?"+r.URL.RawQuery)
		if strings.HasSuffix(r.URL.Path, "/geocode/geo") {
			_, _ = w.Write([]byte(geocodeBody))
			return
		}
		_, _ = w.Write([]byte(weatherBody))
	}))
	t.Cleanup(srv.Close)

	fetcher, err := newAmap(cfg, weather.Deps{Client: srv.Client()})
	if err != nil {
		t.Fatalf("newAmap: %v", err)
	}
	a := fetcher.(*amap)
	a.baseURL = srv.URL + "/v3/weather/weatherInfo"
	a.geocodeURL = srv.URL + "/v3/geocode/geo"
	return a, &calls
}

const amapGeocodeSample = `{
	"status": "1", "info": "OK", "infocode": "10000",
	"geocodes": [{
		"formatted_address": "广西壮族自治区南宁市青秀区",
		"adcode": "450103", "level": "区县"
	}]
}`

// A place name costs one geocode request; the resolved code is then used for the
// weather query and cached, so the second poll does not ask again.
func TestAmapResolvesPlaceName(t *testing.T) {
	a, calls := newTestAmapRouted(t, config.WeatherConfig{APIKey: "k", Adcode: "南宁"}, amapGeocodeSample, amapSample)

	if _, err := a.Fetch(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(*calls) != 2 {
		t.Fatalf("calls = %v, want one geocode then one weather request", *calls)
	}
	if !strings.Contains((*calls)[0], "/v3/geocode/geo") || !strings.Contains((*calls)[0], "address=") {
		t.Errorf("first call %q should be the geocode lookup", (*calls)[0])
	}
	if !strings.Contains((*calls)[1], "city=450103") {
		t.Errorf("weather call %q should use the resolved adcode", (*calls)[1])
	}

	// Cached: a second fetch must not hit the geocoder again.
	if _, err := a.Fetch(context.Background()); err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if len(*calls) != 3 {
		t.Errorf("calls after second fetch = %v, want exactly one more weather request", *calls)
	}
}

func TestAmapCodeSkipsGeocode(t *testing.T) {
	a, calls := newTestAmapRouted(t, config.WeatherConfig{APIKey: "k", Adcode: "110000"}, amapGeocodeSample, amapSample)

	if _, err := a.Fetch(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(*calls) != 1 || !strings.Contains((*calls)[0], "city=110000") {
		t.Errorf("calls = %v, want a single weather request and no geocode", *calls)
	}
}

func TestAmapGeocodeFailureSurfacesInfocode(t *testing.T) {
	body := `{"status":"0","info":"INVALID_USER_KEY","infocode":"10001"}`
	a, calls := newTestAmapRouted(t, config.WeatherConfig{APIKey: "bad", Adcode: "南宁"}, body, amapSample)

	_, err := a.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected a geocode error")
	}
	if !strings.Contains(err.Error(), "10001") || !strings.Contains(err.Error(), "invalid key") {
		t.Errorf("error %q should carry the infocode and its hint", err)
	}
	if len(*calls) != 1 {
		t.Errorf("calls = %v, want only the failed geocode request", *calls)
	}
}

func TestAmapGeocodeWithoutMatchExplainsFallback(t *testing.T) {
	a, _ := newTestAmapRouted(t, config.WeatherConfig{APIKey: "k", Adcode: "不存在的城"}, `{"status":"1","infocode":"10000","geocodes":[]}`, amapSample)

	_, err := a.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "six-digit adcode") {
		t.Errorf("error %v should suggest entering an adcode", err)
	}
}

func TestAmapFactoryValidation(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.WeatherConfig
		want string
	}{
		{"no key", config.WeatherConfig{Adcode: "110000"}, "api_key required"},
		{"no adcode", config.WeatherConfig{APIKey: "k"}, "adcode required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newAmap(tc.cfg, weather.Deps{})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v should mention %q", err, tc.want)
			}
		})
	}
}
