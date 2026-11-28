package startup_test

import (
	"testing"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/startup"
	"github.com/MateEke/picture-frame/internal/testutil"
	weatheradapter "github.com/MateEke/picture-frame/internal/weather/adapter"
)

func TestNewDisplayController(t *testing.T) {
	tests := []struct {
		name    string
		cfg     config.DisplayConfig
		wantErr bool
	}{
		{"wlopm default requires output", config.DisplayConfig{Backend: "", Output: ""}, true},
		{"wlopm default with output", config.DisplayConfig{Backend: "", Output: "HDMI-A-1"}, false},
		{"wlopm explicit", config.DisplayConfig{Backend: config.DisplayBackendWlopm, Output: "HDMI-A-1"}, false},
		{"vcgencmd", config.DisplayConfig{Backend: config.DisplayBackendVcgencmd}, false},
		{"unknown backend", config.DisplayConfig{Backend: "bogus"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl, err := startup.NewDisplayController(testutil.NopLogger(), tc.cfg)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ctrl == nil {
				t.Error("got a nil controller")
			}
		})
	}
}

func TestWeatherEnabled(t *testing.T) {
	tests := []struct {
		name       string
		weather    config.WeatherConfig
		production bool
		want       bool
	}{
		// Legacy configs: an api_key alone still means OpenWeatherMap.
		{"api key in prod", config.WeatherConfig{APIKey: "k"}, true, true},
		{"api key in dev", config.WeatherConfig{APIKey: "k"}, false, true},
		// Keyless default: a location is all Open-Meteo needs, in dev and prod.
		{"location only in prod uses openmeteo", config.WeatherConfig{Lat: 47.5}, true, true},
		{"location (lon) only in dev uses openmeteo", config.WeatherConfig{Lon: 19.0}, false, true},
		{"no key, no location in dev disabled", config.WeatherConfig{}, false, false},
		{"no key, no location in prod disabled", config.WeatherConfig{}, true, false},
		// Explicit providers must be complete.
		{"mock in dev", config.WeatherConfig{Provider: config.WeatherProviderMock}, false, true},
		{"mock in prod disabled", config.WeatherConfig{Provider: config.WeatherProviderMock}, true, false},
		{"qweather without host disabled",
			config.WeatherConfig{Provider: config.WeatherProviderQWeather, APIKey: "k", Lat: 1, Lon: 2}, true, false},
		{"sojson without city code disabled",
			config.WeatherConfig{Provider: config.WeatherProviderSojson}, true, false},
		{"amap complete",
			config.WeatherConfig{Provider: config.WeatherProviderAmap, APIKey: "k", Adcode: "110000"}, true, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := startup.WeatherEnabled(&config.Config{Weather: tc.weather}, tc.production)
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBuildWeatherFetcher(t *testing.T) {
	tests := []struct {
		name       string
		weather    config.WeatherConfig
		production bool
		wantNil    bool
		wantOWM    bool // non-nil result: true = OpenWeatherMap client
	}{
		{"api key uses owm", config.WeatherConfig{APIKey: "k", Units: "metric"}, true, false, true},
		{"explicit owm", config.WeatherConfig{Provider: config.WeatherProviderOWM, APIKey: "k"}, true, false, true},
		{"location uses openmeteo", config.WeatherConfig{Lat: 47.5}, false, false, false},
		{"explicit openmeteo", config.WeatherConfig{Provider: config.WeatherProviderOpenMeteo, Lat: 1, Lon: 2}, true, false, false},
		{"dev mock", config.WeatherConfig{Provider: config.WeatherProviderMock}, false, false, false},
		{"dev without location disables", config.WeatherConfig{}, false, true, false},
		{"prod without location disables", config.WeatherConfig{}, true, true, false},
		{"qweather without host disables",
			config.WeatherConfig{Provider: config.WeatherProviderQWeather, APIKey: "k", Lat: 1, Lon: 2}, true, true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := startup.BuildWeatherFetcher(testutil.NopLogger(), &config.Config{Weather: tc.weather}, tc.production)
			if (got == nil) != tc.wantNil {
				t.Errorf("got nil = %v, want nil = %v", got == nil, tc.wantNil)
			}
			if tc.wantNil {
				return
			}
			if _, isOWM := got.(*weatheradapter.OWM); isOWM != tc.wantOWM {
				t.Errorf("OWM client = %v, want %v (got %T)", isOWM, tc.wantOWM, got)
			}
		})
	}
}

func TestNewRotatorWlopm(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir()) // keep the intent file out of the real runtime dir
	if r := startup.NewRotator(testutil.NopLogger(), config.DisplayConfig{Backend: config.DisplayBackendWlopm, Output: "HDMI-A-1"}); r == nil {
		t.Error("wlopm: expected a rotator")
	}
	if r := startup.NewRotator(testutil.NopLogger(), config.DisplayConfig{Backend: "", Output: "HDMI-A-1"}); r == nil {
		t.Error("empty backend (defaults to wlopm): expected a rotator")
	}
}

func TestNewRotatorVcgencmdNil(t *testing.T) {
	if r := startup.NewRotator(testutil.NopLogger(), config.DisplayConfig{Backend: config.DisplayBackendVcgencmd}); r != nil {
		t.Error("vcgencmd: expected nil rotator")
	}
}
