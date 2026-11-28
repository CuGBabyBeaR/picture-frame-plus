package weather_test

import (
	"testing"

	"github.com/MateEke/picture-frame/internal/weather"
)

func TestFromWMO(t *testing.T) {
	cases := []struct {
		code  int
		isDay bool
		want  string
	}{
		{0, true, "01d"},
		{0, false, "01n"},
		{1, true, "02d"},
		{2, true, "03d"},
		{3, false, "04n"},
		{45, true, "50d"},
		{48, true, "50d"},
		{51, true, "09d"},
		{57, true, "09d"},
		{61, true, "10d"},
		{66, false, "10n"},
		{71, true, "13d"},
		{77, true, "13d"},
		{80, true, "10d"},
		{82, true, "10d"},
		{85, true, "13d"},
		{86, true, "13d"},
		{95, true, "11d"},
		{99, false, "11n"},
		{123, true, "01d"}, // unknown code: never blank the overlay
	}
	for _, tc := range cases {
		if got := weather.FromWMO(tc.code, tc.isDay); got != tc.want {
			t.Errorf("FromWMO(%d, %v) = %q, want %q", tc.code, tc.isDay, got, tc.want)
		}
	}
}

func TestFromQWeather(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{100, "01d"}, // sunny
		{101, "02d"}, // partly cloudy
		{102, "03d"}, // few clouds
		{103, "02d"},
		{104, "04d"}, // overcast
		{150, "01n"}, // sunny, night
		{151, "02n"},
		{152, "03n"},
		{153, "02n"},
		{300, "10d"}, // shower
		{302, "11d"}, // thundershower
		{304, "11d"}, // thundershower with hail
		{305, "10d"}, // light rain
		{309, "09d"}, // drizzle
		{399, "10d"},
		{400, "13d"}, // light snow
		{499, "13d"},
		{500, "50d"}, // mist
		{509, "50d"}, // heavy fog
		{515, "50d"},
		{900, "01d"}, // hot
		{901, "01d"}, // cold
		{999, "01d"}, // unknown
	}
	for _, tc := range cases {
		if got := weather.FromQWeather(tc.code); got != tc.want {
			t.Errorf("FromQWeather(%d) = %q, want %q", tc.code, got, tc.want)
		}
	}
}

func TestFromText(t *testing.T) {
	cases := []struct {
		text  string
		want  string
		known bool
	}{
		{"晴", "01d", true},
		{"多云", "03d", true},
		{"阴", "04d", true},
		{"小雨", "10d", true},
		{"中到大雨", "10d", true},
		{"雷阵雨伴有冰雹", "11d", true}, // hail beats rain/thunder wording
		{"小雪", "13d", true},
		{"雨夹雪", "13d", true}, // snow wins over rain
		{"雾", "50d", true},
		{"中度霾", "50d", true},
		{"扬沙", "50d", true},
		{"Light rain", "10d", true},
		{"Sunny", "01d", true},
		{"  晴  ", "01d", true},
		{"未知现象", "01d", false},
		{"", "01d", false},
	}
	for _, tc := range cases {
		got, known := weather.FromText(tc.text)
		if got != tc.want || known != tc.known {
			t.Errorf("FromText(%q) = (%q, %v), want (%q, %v)", tc.text, got, known, tc.want, tc.known)
		}
	}
}
