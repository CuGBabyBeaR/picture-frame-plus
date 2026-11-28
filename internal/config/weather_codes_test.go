package config_test

import (
	"testing"

	"github.com/MateEke/picture-frame/internal/config"
)

func TestIsAdcode(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"110000", true}, // Beijing
		{"450100", true}, // Nanning
		{"810000", true}, // Hong Kong
		{"820000", true}, // Macau
		{"710000", true}, // Taiwan
		{"4501", false},  // truncated
		{"4501000", false},
		{"990000", false}, // no such province prefix
		{"010100", false},
		{"45010a", false},
		{"101010100", false}, // sojson code, not an adcode
		{"", false},
	}
	for _, tc := range cases {
		if got := config.IsAdcode(tc.in); got != tc.want {
			t.Errorf("IsAdcode(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestIsCityCode(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"101010100", true},
		{"101300101", true},
		{"10101010", false}, // eight digits
		{"1010101001", false},
		{"102010100", false}, // wrong prefix
		{"450100", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := config.IsCityCode(tc.in); got != tc.want {
			t.Errorf("IsCityCode(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestIsPlaceName(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"南宁", true},
		{"南宁市青秀区", true},
		{"Nanning", true},
		{"110000", false}, // a code, never a name
		{"999999", false}, // digits stay a (bad) code
		{"  ", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := config.IsPlaceName(tc.in); got != tc.want {
			t.Errorf("IsPlaceName(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// NormalizeAdcode accepts what users paste, but never rewrites a bare digits
// string: a typo must reach Validate instead of turning into some other code.
func TestNormalizeAdcode(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"  110000  ", "110000"},
		{`"110000"`, "110000"},
		{"4501", "4501"},
		{"4501000", "4501000"},
		{"https://lbs.amap.com/district/450100", "450100"},
		{"450100?foo=1", "450100"},
		{"南宁", "南宁"},
		{"https://example.com/no-code", "https://example.com/no-code"},
	}
	for _, tc := range cases {
		if got := config.NormalizeAdcode(tc.in); got != tc.want {
			t.Errorf("NormalizeAdcode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeCityCode(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{" 101010100 ", "101010100"},
		{"10101010", "10101010"},
		{"https://www.weather.com.cn/weather/101010100.shtml", "101010100"},
		{"南宁", "南宁"},
	}
	for _, tc := range cases {
		if got := config.NormalizeCityCode(tc.in); got != tc.want {
			t.Errorf("NormalizeCityCode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
