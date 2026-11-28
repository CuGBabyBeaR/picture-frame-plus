package weather_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/MateEke/picture-frame/internal/config"
	"github.com/MateEke/picture-frame/internal/state"
	"github.com/MateEke/picture-frame/internal/testutil"
	"github.com/MateEke/picture-frame/internal/weather"

	// Registration side effects: every shipped provider must be reachable by name.
	_ "github.com/MateEke/picture-frame/internal/weather/adapter"
	_ "github.com/MateEke/picture-frame/internal/weather/mock"
)

type stubProvider struct{ payload state.WeatherPayload }

func (s stubProvider) Fetch(context.Context) (state.WeatherPayload, error) { return s.payload, nil }

func TestBuildUnknownProvider(t *testing.T) {
	_, err := weather.Build(config.WeatherConfig{Provider: "nope"}, weather.Deps{})
	if err == nil {
		t.Fatal("expected an error for an unregistered provider")
	}
	if !strings.Contains(err.Error(), "unknown weather provider") {
		t.Errorf("error %q should name the problem", err)
	}
}

func TestBuildUsesRegisteredFactory(t *testing.T) {
	weather.Register("stub-build", func(config.WeatherConfig, weather.Deps) (weather.Fetcher, error) {
		return stubProvider{payload: state.WeatherPayload{IconCode: "01d", Temp: 21}}, nil
	})

	got, err := weather.Build(config.WeatherConfig{Provider: "stub-build"}, weather.Deps{Log: testutil.NopLogger()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	payload, err := got.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected fetch error: %v", err)
	}
	if payload.Temp != 21 {
		t.Errorf("temp = %v, want 21", payload.Temp)
	}
}

func TestBuildWrapsFactoryError(t *testing.T) {
	weather.Register("stub-fails", func(config.WeatherConfig, weather.Deps) (weather.Fetcher, error) {
		return nil, errors.New("boom")
	})

	_, err := weather.Build(config.WeatherConfig{Provider: "stub-fails"}, weather.Deps{})
	if err == nil || !strings.Contains(err.Error(), "stub-fails") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("error %v should name the provider and keep the cause", err)
	}
}

func TestRegisterRejectsDuplicates(t *testing.T) {
	weather.Register("stub-dup", func(config.WeatherConfig, weather.Deps) (weather.Fetcher, error) {
		return stubProvider{}, nil
	})
	defer func() {
		if recover() == nil {
			t.Error("expected a panic when registering the same provider twice")
		}
	}()
	weather.Register("stub-dup", func(config.WeatherConfig, weather.Deps) (weather.Fetcher, error) {
		return stubProvider{}, nil
	})
}

// Every provider advertised in config must resolve through the registry; a
// missing import would otherwise only show up as "weather disabled" at runtime.
func TestShippedProvidersAreRegistered(t *testing.T) {
	names := weather.Names()
	for _, name := range config.WeatherProviders() {
		if !slices.Contains(names, name) {
			t.Errorf("provider %q is listed in config but not registered (registered: %v)", name, names)
		}
	}
}
