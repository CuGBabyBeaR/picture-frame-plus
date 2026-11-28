package adapter

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/state"
	"github.com/MateEke/picture-frame/internal/weather"
)

// qweatherNowPath is appended to the account-specific host. QWeather serves every
// subscriber from its own host name, so there is no shared default domain here.
const qweatherNowPath = "/v7/weather/now"

// qweatherCodes explains the error codes QWeather puts in a 200 response body.
// The API answers HTTP 200 even for auth and quota failures, so the body code is
// the only signal; without this map the log would just say "code 401".
var qweatherCodes = map[string]string{
	"204": "no data for this location",
	"400": "bad request, check the coordinates",
	"401": "authentication failed, check host and api key",
	"402": "quota exceeded or subscription inactive",
	"403": "no permission for this endpoint (host and key must belong to the same account)",
	"404": "location or data not found",
	"429": "rate limit exceeded, raise poll_interval",
	"500": "provider server error",
}

// qweather fetches current conditions from QWeather (和风天气). Every numeric
// field arrives as a string, so parsing is explicit and a missing reading fails
// the fetch instead of publishing a zero that would look like 0°C.
type qweather struct {
	baseURL string // full /v7/weather/now URL
	apiKey  string
	lat     float64
	lon     float64
	units   string
	client  *http.Client
}

func init() {
	weather.Register(config.WeatherProviderQWeather, newQWeather)
}

// newQWeather builds the adapter. The host is mandatory: QWeather rejects its
// public domains, so the account-specific host is the only working endpoint.
func newQWeather(cfg config.WeatherConfig, deps weather.Deps) (weather.Fetcher, error) {
	host, err := normalizeHost(cfg.Host)
	if err != nil {
		return nil, err
	}
	if cfg.APIKey == "" {
		return nil, errors.New("api_key required")
	}
	if !cfg.HasLocation() {
		return nil, errNoLocation
	}
	return &qweather{
		baseURL: "https://" + host + qweatherNowPath,
		apiKey:  cfg.APIKey,
		lat:     cfg.Lat,
		lon:     cfg.Lon,
		units:   orDefaultUnits(cfg.Units),
		client:  httpClient(deps),
	}, nil
}

// normalizeHost accepts what users paste: with or without a scheme, with or
// without a trailing slash.
func normalizeHost(host string) (string, error) {
	h := strings.TrimSpace(host)
	h = strings.TrimPrefix(h, "https://")
	h = strings.TrimPrefix(h, "http://")
	h = strings.TrimSuffix(h, "/")
	if h == "" {
		return "", errors.New("host required (account-specific QWeather API host)")
	}
	return h, nil
}

// qweatherNowResponse is the subset of /v7/weather/now we use.
type qweatherNowResponse struct {
	Code string `json:"code"`
	Now  struct {
		Temp     string `json:"temp"`
		Humidity string `json:"humidity"`
		Icon     string `json:"icon"`
		Text     string `json:"text"`
	} `json:"now"`
}

// Fetch retrieves current conditions for the configured coordinates.
func (q *qweather) Fetch(ctx context.Context) (state.WeatherPayload, error) {
	// QWeather expects "longitude,latitude" in this order.
	qp := url.Values{}
	qp.Set("location", formatCoord(q.lon)+","+formatCoord(q.lat))

	req, err := newRequest(ctx, q.baseURL+"?"+qp.Encode(),
		map[string]string{"X-QW-Api-Key": q.apiKey})
	if err != nil {
		return state.WeatherPayload{}, fmt.Errorf("qweather: build request: %w", err)
	}
	var body qweatherNowResponse
	if err := fetchJSON(q.client, "qweather", req, &body); err != nil {
		return state.WeatherPayload{}, err
	}
	if body.Code != "200" {
		hint, ok := qweatherCodes[body.Code]
		if !ok {
			hint = "unexpected response code"
		}
		return state.WeatherPayload{}, fmt.Errorf("qweather: api returned code %s (%s)", body.Code, hint)
	}

	temp, ok := atof(body.Now.Temp)
	if !ok {
		return state.WeatherPayload{}, fmt.Errorf("qweather: response missing temperature (code 200)")
	}
	humidity, _ := atof(body.Now.Humidity) // absent humidity is published as 0
	code := atoiOr(body.Now.Icon, 0)
	icon := weather.FromQWeather(code)
	if code == 0 {
		// Unknown icon strings fall back to the condition text, then to clear sky.
		icon, _ = weather.FromText(body.Now.Text)
	}
	return state.WeatherPayload{
		IconCode: icon,
		Temp:     toUnits(temp, q.units),
		Humidity: humidity,
	}, nil
}

// formatCoord renders a coordinate without an exponent, which QWeather rejects.
func formatCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
