package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/MateEke/picture-frame/internal/weather"
)

// maxBodyBytes caps a provider response. The largest payload here (sojson's
// forecast) is tens of KB; the cap only protects the 512MB single-core boards
// from a misbehaving or hijacked endpoint.
const maxBodyBytes = 256 << 10

// errNoLocation is returned by factories for providers that need coordinates.
var errNoLocation = errors.New("lat/lon required")

// httpClient returns the shared client, or a 15s one when the caller passed none
// (unit tests build adapters directly).
func httpClient(deps weather.Deps) *http.Client {
	if deps.Client != nil {
		return deps.Client
	}
	return &http.Client{Timeout: requestTimeout}
}

// loggerOr returns the shared logger, or a discarding one for tests.
func loggerOr(deps weather.Deps) *slog.Logger {
	if deps.Log != nil {
		return deps.Log
	}
	return slog.New(slog.DiscardHandler)
}

// fetchJSON runs req and decodes a JSON body. Non-2xx responses surface the status
// plus a short body excerpt: every provider in this package explains failures in
// the body (wrong key, exhausted quota, invalid host), and that text is what the
// admin log needs to show.
func fetchJSON(client *http.Client, provider string, req *http.Request, dst any) error {
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: request: %w", provider, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return fmt.Errorf("%s: unexpected status %d: %s", provider, resp.StatusCode, trimBody(body))
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBodyBytes)).Decode(dst); err != nil {
		return fmt.Errorf("%s: decode response: %w", provider, err)
	}
	return nil
}

// trimBody renders a body excerpt for error messages on one line.
func trimBody(b []byte) string {
	s := string(b)
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r' || s[len(s)-1] == ' ') {
		s = s[:len(s)-1]
	}
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// orDefaultUnits normalises an empty units value to metric, the config default.
func orDefaultUnits(units string) string {
	if units == "" {
		return defaultUnits
	}
	return units
}

// roundTemp rounds to one decimal, matching OpenWeatherMap's own precision so the
// kiosk overlay never renders "8.4000000000000004".
func roundTemp(t float64) float64 {
	return math.Round(t*10) / 10
}

// toUnits converts a Celsius reading into the configured output unit. Every
// Chinese source reports Celsius, so the conversion happens here rather than in
// the kiosk: the overlay only ever sees one scale.
func toUnits(celsius float64, units string) float64 {
	switch units {
	case "imperial":
		return roundTemp(celsius*9/5 + 32)
	case "standard":
		return roundTemp(celsius + kelvinOffset)
	default:
		return roundTemp(celsius)
	}
}

// atof reads a provider's string-encoded number. ok is false for "" or junk,
// which these APIs send for readings they do not have.
func atof(s string) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, false
	}
	return f, true
}

// atoiOr reads a string-encoded integer, falling back to def when unparsable.
func atoiOr(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}

// newRequest builds a GET request with the given headers.
func newRequest(ctx context.Context, url string, headers map[string]string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}
