package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/state"
	"github.com/MateEke/picture-frame/internal/weather"
)

const (
	amapWeatherURL = "https://restapi.amap.com/v3/weather/weatherInfo"
	// amapGeocodeURL turns a place name into the adcode the weather endpoint wants.
	amapGeocodeURL = "https://restapi.amap.com/v3/geocode/geo"
)

// amapInfocodes explains the failures users actually hit. 10009 means the key is
// not a "Web service" key, which is the single most common setup mistake: a
// JavaScript or Android key looks valid in the console but is rejected here.
var amapInfocodes = map[string]string{
	"10001": "invalid key",
	"10003": "daily quota exceeded for this key",
	"10009": `wrong key type, create a "Web service" key (not JavaScript/Android/iOS)`,
	"10010": "ip restriction on this key",
	"10012": "key is not enabled for the weather service",
	"10021": "monthly quota exceeded",
	"10029": "concurrency limit, raise poll_interval",
	"20003": "unknown adcode, check the district code",
}

// amap fetches current conditions from 高德/Amap. The API returns a Chinese
// condition word instead of an icon code, so the icon comes from weather.FromText.
//
// The weather endpoint is addressed by adcode. When the user typed a place name
// instead, place keeps it and the first Fetch resolves it through the geocode
// endpoint; the resolved code is then reused for the life of the process.
type amap struct {
	apiKey     string
	adcode     string // six-digit code; empty until place is resolved
	place      string // name the user typed, resolved once
	units      string
	baseURL    string
	geocodeURL string
	client     *http.Client
	log        *slog.Logger
}

func init() {
	weather.Register(config.WeatherProviderAmap, newAmap)
}

// newAmap builds the adapter. The adcode (not lat/lon) selects the district, but
// a place name is accepted and resolved on first use.
func newAmap(cfg config.WeatherConfig, deps weather.Deps) (weather.Fetcher, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("api_key required")
	}
	if cfg.Adcode == "" {
		return nil, errors.New("adcode required (administrative district code or place name)")
	}
	a := &amap{
		apiKey:     cfg.APIKey,
		units:      orDefaultUnits(cfg.Units),
		baseURL:    amapWeatherURL,
		geocodeURL: amapGeocodeURL,
		client:     httpClient(deps),
		log:        loggerOr(deps),
	}
	if config.IsPlaceName(cfg.Adcode) {
		a.place = cfg.Adcode
	} else {
		a.adcode = cfg.Adcode
	}
	return a, nil
}

// amapResponse is the subset of the lives (base) payload we use.
type amapResponse struct {
	Status   string `json:"status"` // "1" is success; the rest are error strings/numbers
	Info     string `json:"info"`
	Infocode string `json:"infocode"`
	Lives    []struct {
		Weather     string `json:"weather"`
		Temperature string `json:"temperature"`
		// The float variants keep the decimal the integer field rounds away.
		TemperatureFloat string `json:"temperature_float"`
		Humidity         string `json:"humidity"`
		HumidityFloat    string `json:"humidity_float"`
	} `json:"lives"`
}

// amapGeocodeResponse is the subset of /v3/geocode/geo we use: the first match
// is the district whose adcode the weather endpoint accepts.
type amapGeocodeResponse struct {
	Status   string `json:"status"`
	Info     string `json:"info"`
	Infocode string `json:"infocode"`
	Geocodes []struct {
		FormattedAddress string `json:"formatted_address"`
		Adcode           string `json:"adcode"`
		Level            string `json:"level"`
	} `json:"geocodes"`
}

// resolve turns a place name into an adcode. It runs at most once per process:
// the poller calls Fetch from a single goroutine, so no lock is needed, and a
// failure simply returns an error for the poll loop to retry with backoff.
func (a *amap) resolve(ctx context.Context) error {
	if a.adcode != "" || a.place == "" {
		return nil
	}
	q := url.Values{}
	q.Set("key", a.apiKey)
	q.Set("address", a.place)

	req, err := newRequest(ctx, a.geocodeURL+"?"+q.Encode(), nil)
	if err != nil {
		return fmt.Errorf("amap: build geocode request: %w", err)
	}
	var body amapGeocodeResponse
	if err := fetchJSON(a.client, "amap", req, &body); err != nil {
		return err
	}
	if body.Status != "1" {
		hint, ok := amapInfocodes[body.Infocode]
		if !ok {
			hint = strings.TrimSpace(body.Info)
		}
		return fmt.Errorf("amap: geocode status %q infocode %s (%s)",
			body.Status, body.Infocode, hint)
	}
	if len(body.Geocodes) == 0 || body.Geocodes[0].Adcode == "" {
		return fmt.Errorf("amap: no district found for %q; enter a six-digit adcode instead", a.place)
	}
	match := body.Geocodes[0]
	a.adcode = match.Adcode
	// Keep the resolution visible: "which district did my city name become" is
	// the first question when the reading looks wrong.
	a.log.Info("amap: resolved place name to adcode",
		"place", a.place, "adcode", match.Adcode, "address", match.FormattedAddress, "level", match.Level)
	return nil
}

// Fetch retrieves current conditions for the configured adcode.
func (a *amap) Fetch(ctx context.Context) (state.WeatherPayload, error) {
	if err := a.resolve(ctx); err != nil {
		return state.WeatherPayload{}, err
	}
	q := url.Values{}
	q.Set("key", a.apiKey)
	q.Set("city", a.adcode)
	q.Set("extensions", "base")

	req, err := newRequest(ctx, a.baseURL+"?"+q.Encode(), nil)
	if err != nil {
		return state.WeatherPayload{}, fmt.Errorf("amap: build request: %w", err)
	}
	var body amapResponse
	if err := fetchJSON(a.client, "amap", req, &body); err != nil {
		return state.WeatherPayload{}, err
	}
	if body.Status != "1" {
		hint, ok := amapInfocodes[body.Infocode]
		if !ok {
			hint = strings.TrimSpace(body.Info)
		}
		return state.WeatherPayload{}, fmt.Errorf("amap: status %q infocode %s (%s)",
			body.Status, body.Infocode, hint)
	}
	if len(body.Lives) == 0 {
		return state.WeatherPayload{}, fmt.Errorf("amap: response has no live weather for adcode %q", a.adcode)
	}

	live := body.Lives[0]
	temp, ok := atof(firstNonEmpty(live.TemperatureFloat, live.Temperature))
	if !ok {
		return state.WeatherPayload{}, fmt.Errorf("amap: response missing temperature for adcode %q", a.adcode)
	}
	humidity, _ := atof(firstNonEmpty(live.HumidityFloat, live.Humidity))
	icon, known := weather.FromText(live.Weather)
	if !known {
		// FromText already fell back to clear sky; log the wording so an unmapped
		// condition can be added to iconmap's rules instead of staying invisible.
		a.log.Debug("amap: unmapped condition text", "text", live.Weather)
	}
	return state.WeatherPayload{
		IconCode: icon,
		Temp:     toUnits(temp, a.units),
		Humidity: humidity,
	}, nil
}

// firstNonEmpty returns the first non-blank candidate.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
