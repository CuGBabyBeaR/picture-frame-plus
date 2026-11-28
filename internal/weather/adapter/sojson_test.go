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

const sojsonSample = `{
	"cityInfo": {"city": "北京市", "citykey": "101010100"},
	"city": "北京",
	"status": 200,
	"message": "success",
	"data": {
		"shidu": "48%",
		"wendu": "8.00",
		"forecast": [
			{"date": "28", "type": "晴", "high": "高温 9℃", "low": "低温 -1℃"},
			{"date": "29", "type": "多云", "high": "高温 7℃", "low": "低温 -2℃"}
		]
	}
}`

// newTestSojson builds the adapter against a stub server.
func newTestSojson(t *testing.T, cfg config.WeatherConfig, body string) (*sojson, *string) {
	t.Helper()
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	fetcher, err := newSojson(cfg, weather.Deps{Client: srv.Client()})
	if err != nil {
		t.Fatalf("newSojson: %v", err)
	}
	s := fetcher.(*sojson)
	s.baseURL = srv.URL + "/api/weather/city/"
	return s, &path
}

func TestSojsonFetchSuccess(t *testing.T) {
	s, path := newTestSojson(t, config.WeatherConfig{CityCode: "101010100"}, sojsonSample)

	got, err := s.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// wendu "8.00" -> 8, shidu "48%" -> 48, forecast[0].type 晴 -> clear day.
	want := state.WeatherPayload{IconCode: "01d", Temp: 8, Humidity: 48}
	if got != want {
		t.Errorf("payload = %+v, want %+v", got, want)
	}
	if *path != "/api/weather/city/101010100" {
		t.Errorf("path = %q, want the city code in the path", *path)
	}
}

func TestSojsonUnits(t *testing.T) {
	s, _ := newTestSojson(t, config.WeatherConfig{CityCode: "101010100", Units: "imperial"}, sojsonSample)

	got, err := s.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Temp != 46.4 { // 8C -> 46.4F
		t.Errorf("temp = %v, want 46.4", got.Temp)
	}
}

func TestSojsonErrorStatus(t *testing.T) {
	body := `{"status": 500, "message": "系统维护中"}`
	s, _ := newTestSojson(t, config.WeatherConfig{CityCode: "101010100"}, body)

	_, err := s.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "系统维护中") {
		t.Errorf("error %q should carry the status and message", err)
	}
}

func TestSojsonMissingTemperature(t *testing.T) {
	body := `{"status":200,"message":"success","data":{"shidu":"48%"}}`
	s, _ := newTestSojson(t, config.WeatherConfig{CityCode: "101010100"}, body)

	if _, err := s.Fetch(context.Background()); err == nil {
		t.Fatal("expected an error when wendu is absent")
	}
}

func TestSojsonEmptyForecast(t *testing.T) {
	// No forecast entry: the temperature still publishes, the icon falls back.
	body := `{"status":200,"message":"success","data":{"shidu":"48%","wendu":"8.00"}}`
	s, _ := newTestSojson(t, config.WeatherConfig{CityCode: "101010100"}, body)

	got, err := s.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.IconCode != "01d" {
		t.Errorf("icon = %q, want the clear-sky fallback", got.IconCode)
	}
}

func TestSojsonRejectsUnsafeCityCode(t *testing.T) {
	s, _ := newTestSojson(t, config.WeatherConfig{CityCode: "101010100"}, sojsonSample)
	// The code goes into the request path, so anything that could rewrite it must fail.
	s.cityCode = "101010100/../evil"

	if _, err := s.Fetch(context.Background()); err == nil {
		t.Fatal("expected an error for a city code containing path separators")
	}
}

func TestSojsonFactoryValidation(t *testing.T) {
	if _, err := newSojson(config.WeatherConfig{}, weather.Deps{}); err == nil {
		t.Fatal("expected an error when city_code is missing")
	}
}
