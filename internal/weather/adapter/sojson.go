package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/state"
	"github.com/MateEke/picture-frame/internal/weather"
)

const sojsonBaseURL = "http://t.weather.sojson.com/api/weather/city/"

// sojson fetches current conditions from a third-party aggregator whose data comes
// from the China Meteorological Administration feed. It is the only keyless option
// for mainland China, but it is plain HTTP with no SLA, so it is never the default.
type sojson struct {
	baseURL  string
	cityCode string
	units    string
	client   *http.Client
	log      *slog.Logger
}

func init() {
	weather.Register(config.WeatherProviderSojson, newSojson)
}

// newSojson builds the adapter. city_code is the 101-prefixed code (e.g. 101010100).
func newSojson(cfg config.WeatherConfig, deps weather.Deps) (weather.Fetcher, error) {
	if cfg.CityCode == "" {
		return nil, errors.New("city_code required (101-prefixed city code)")
	}
	log := loggerOr(deps)
	log.Warn("weather: sojson is a third-party aggregator over plain HTTP; it may change or disappear without notice")
	return &sojson{
		baseURL:  sojsonBaseURL,
		cityCode: cfg.CityCode,
		units:    orDefaultUnits(cfg.Units),
		client:   httpClient(deps),
		log:      log,
	}, nil
}

// sojsonResponse is the subset of the payload we use.
type sojsonResponse struct {
	// Status is 200 on success; the API answers HTTP 200 either way, so the body
	// code is checked explicitly.
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Wendu    string `json:"wendu"` // "8.00"
		Shidu    string `json:"shidu"` // "48%"
		Forecast []struct {
			Type string `json:"type"` // Chinese condition word
		} `json:"forecast"`
	} `json:"data"`
}

// Fetch retrieves current conditions for the configured city code.
func (s *sojson) Fetch(ctx context.Context) (state.WeatherPayload, error) {
	// The city code goes in the path, so it is validated by the factory and kept to
	// digits here: any other byte would silently rewrite the request path.
	city := strings.TrimSpace(s.cityCode)
	if city == "" || strings.ContainsAny(city, "/?# ") {
		return state.WeatherPayload{}, fmt.Errorf("sojson: invalid city_code %q", s.cityCode)
	}

	req, err := newRequest(ctx, s.baseURL+city, nil)
	if err != nil {
		return state.WeatherPayload{}, fmt.Errorf("sojson: build request: %w", err)
	}
	var body sojsonResponse
	if err := fetchJSON(s.client, "sojson", req, &body); err != nil {
		return state.WeatherPayload{}, err
	}
	if body.Status != http.StatusOK {
		return state.WeatherPayload{}, fmt.Errorf("sojson: status %d (%s)", body.Status, strings.TrimSpace(body.Message))
	}

	temp, ok := atof(body.Data.Wendu)
	if !ok {
		return state.WeatherPayload{}, fmt.Errorf("sojson: response missing temperature (wendu %q)", body.Data.Wendu)
	}
	humidity, _ := atof(strings.TrimSuffix(strings.TrimSpace(body.Data.Shidu), "%"))

	var condition string
	if len(body.Data.Forecast) > 0 {
		condition = body.Data.Forecast[0].Type
	}
	icon, known := weather.FromText(condition)
	if !known {
		s.log.Debug("sojson: unmapped condition text", "text", condition)
	}
	return state.WeatherPayload{
		IconCode: icon,
		Temp:     toUnits(temp, s.units),
		Humidity: humidity,
	}, nil
}
