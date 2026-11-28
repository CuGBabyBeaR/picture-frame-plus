package adapter

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/state"
	"github.com/MateEke/picture-frame/internal/weather"
)

const openMeteoBaseURL = "https://api.open-meteo.com/v1/forecast"

// kelvinOffset converts Celsius to Kelvin for units = "standard".
const kelvinOffset = 273.15

// openMeteo fetches current conditions from Open-Meteo, which needs no API key.
// It is the default provider, so a fresh install shows weather as soon as lat/lon
// are configured.
type openMeteo struct {
	lat     float64
	lon     float64
	units   string
	baseURL string
	client  *http.Client
}

func init() {
	weather.Register(config.WeatherProviderOpenMeteo, newOpenMeteo)
}

// newOpenMeteo builds the adapter; coordinates are mandatory because Open-Meteo
// (unlike the keyed providers) has no notion of a default user location.
func newOpenMeteo(cfg config.WeatherConfig, deps weather.Deps) (weather.Fetcher, error) {
	if !cfg.HasLocation() {
		return nil, errNoLocation
	}
	return &openMeteo{
		lat:     cfg.Lat,
		lon:     cfg.Lon,
		units:   orDefaultUnits(cfg.Units),
		baseURL: openMeteoBaseURL,
		client:  httpClient(deps),
	}, nil
}

// openMeteoResponse is the subset of the /v1/forecast payload we use.
type openMeteoResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		Humidity    float64 `json:"relative_humidity_2m"`
		WeatherCode int     `json:"weather_code"`
		IsDay       int     `json:"is_day"`
	} `json:"current"`
}

// Fetch retrieves current conditions for the configured coordinates.
func (o *openMeteo) Fetch(ctx context.Context) (state.WeatherPayload, error) {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(o.lat, 'f', -1, 64))
	q.Set("longitude", strconv.FormatFloat(o.lon, 'f', -1, 64))
	q.Set("current", "temperature_2m,relative_humidity_2m,weather_code,is_day")
	q.Set("timezone", "auto")
	// Open-Meteo serves Celsius natively and Fahrenheit on request; Kelvin is
	// derived below.
	if o.units == "imperial" {
		q.Set("temperature_unit", "fahrenheit")
	}

	req, err := newRequest(ctx, o.baseURL+"?"+q.Encode(), nil)
	if err != nil {
		return state.WeatherPayload{}, fmt.Errorf("openmeteo: build request: %w", err)
	}
	var body openMeteoResponse
	if err := fetchJSON(o.client, "openmeteo", req, &body); err != nil {
		return state.WeatherPayload{}, err
	}

	temp := body.Current.Temperature
	if o.units == "standard" {
		temp += kelvinOffset
	}
	return state.WeatherPayload{
		IconCode: weather.FromWMO(body.Current.WeatherCode, body.Current.IsDay == 1),
		Temp:     roundTemp(temp),
		Humidity: body.Current.Humidity,
	}, nil
}
