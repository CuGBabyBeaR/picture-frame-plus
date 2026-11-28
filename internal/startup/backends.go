package startup

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/MateEke/picture-frame/internal/config"
	displaypkg "github.com/MateEke/picture-frame/internal/display"
	displayadapter "github.com/MateEke/picture-frame/internal/display/adapter"
	"github.com/MateEke/picture-frame/internal/weather"
	// Blank imports register the provider factories with weather.Build; adding a
	// provider means adding one import here, not editing the control flow.
	_ "github.com/MateEke/picture-frame/internal/weather/adapter"
	_ "github.com/MateEke/picture-frame/internal/weather/mock"
)

// NewDisplayController builds the production controller: wlopm (default) or
// vcgencmd (legacy fkms).
func NewDisplayController(log *slog.Logger, cfg config.DisplayConfig) (displaypkg.Controller, error) {
	switch cfg.Backend {
	case "", config.DisplayBackendWlopm:
		if cfg.Output == "" {
			return nil, fmt.Errorf("display.output is required for the %s backend", config.DisplayBackendWlopm)
		}
		log.Info("display: using wlopm", "output", cfg.Output)
		return displayadapter.NewWlopm(cfg.Output, log), nil
	case config.DisplayBackendVcgencmd:
		log.Info("display: using vcgencmd (legacy fkms)")
		return displayadapter.NewVcgencmd(), nil
	default:
		return nil, fmt.Errorf("unknown display backend %q", cfg.Backend)
	}
}

// NewRotator builds the wlr-randr rotator; nil on vcgencmd (nothing to rotate).
func NewRotator(log *slog.Logger, cfg config.DisplayConfig) displaypkg.Rotator {
	if cfg.Backend != "" && cfg.Backend != config.DisplayBackendWlopm {
		return nil
	}
	return displayadapter.NewWlrRandr(cfg.Output, cfg.Rotation, os.Getenv("XDG_RUNTIME_DIR"), log)
}

// weatherHTTPClient is shared by every provider: one timeout, one keep-alive pool.
// The timeout is generous for a 700MHz board on a slow link but still short enough
// that a dead endpoint cannot pin the poll loop.
var weatherHTTPClient = &http.Client{Timeout: 15 * time.Second}

// WeatherEnabled reports whether a fetcher will run: the selected provider has
// everything it needs. The mock is development-only, and the keyless default still
// needs coordinates, so an unconfigured frame keeps weather off instead of showing
// conditions for (0, 0).
func WeatherEnabled(cfg *config.Config, production bool) bool {
	return weatherReady(cfg.Weather, production)
}

// weatherReady mirrors BuildWeatherFetcher's preconditions so the kiosk payload can
// announce the overlay without building anything.
func weatherReady(w config.WeatherConfig, production bool) bool {
	if w.Provider == "" {
		w.Provider = w.ResolvedProvider()
	}
	switch w.Provider {
	case config.WeatherProviderMock:
		return !production
	case config.WeatherProviderOpenMeteo:
		return w.HasLocation()
	default:
		return len(w.MissingFields()) == 0
	}
}

// BuildWeatherFetcher resolves the configured provider through the weather
// registry. Any failure disables weather (logged) rather than crashing the frame:
// a missing key must not stop the slideshow.
func BuildWeatherFetcher(log *slog.Logger, cfg *config.Config, production bool) weather.Fetcher {
	w := cfg.Weather
	w.Provider = w.ResolvedProvider() // idempotent: also covers configs built in code
	if !weatherReady(w, production) {
		if w.Provider == config.WeatherProviderMock {
			log.Warn(`weather: provider "mock" is development-only; weather disabled`)
		} else {
			log.Info("weather: disabled (incomplete configuration)",
				"provider", w.Provider, "missing", w.MissingFields())
		}
		return nil
	}
	fetcher, err := weather.Build(w, weather.Deps{Log: log, Client: weatherHTTPClient})
	if err != nil {
		log.Error("weather: provider unavailable; weather disabled", "err", err)
		return nil
	}
	log.Info("weather: enabled", "provider", w.Provider, "units", w.Units,
		"lat", w.Lat, "lon", w.Lon)
	return fetcher
}
