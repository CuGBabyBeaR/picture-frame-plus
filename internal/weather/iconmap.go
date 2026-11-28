package weather

import "strings"

// OWM icon codes. The kiosk hard-codes a Meteocons SVG per code (see
// web/src/routes/kiosk/components/weather-icons.ts), so every provider is
// normalised onto this fixed set; nothing else may reach the frontend.
const (
	iconClear       = "01" // clear sky
	iconPartlyCloud = "02" // few clouds
	iconCloud       = "03" // scattered clouds
	iconOvercast    = "04" // broken/overcast
	iconDrizzle     = "09" // drizzle
	iconRain        = "10" // rain and showers
	iconThunder     = "11" // thunderstorm
	iconSnow        = "13" // snow and sleet
	iconMist        = "50" // fog, haze, sand, dust
)

// dayNight appends the OWM d/n suffix.
func dayNight(base string, isDay bool) string {
	if isDay {
		return base + "d"
	}
	return base + "n"
}

// FromWMO maps a WMO 4677 weather code (Open-Meteo) to an OWM code. Unknown codes
// fall back to clear sky so a new WMO code can never blank the overlay.
func FromWMO(code int, isDay bool) string {
	switch code {
	case 1:
		return dayNight(iconPartlyCloud, isDay)
	case 2:
		return dayNight(iconCloud, isDay)
	case 3:
		return dayNight(iconOvercast, isDay)
	case 45, 48:
		return dayNight(iconMist, isDay)
	case 51, 53, 55, 56, 57:
		return dayNight(iconDrizzle, isDay)
	case 61, 63, 65, 66, 67:
		return dayNight(iconRain, isDay)
	case 71, 73, 75, 77:
		return dayNight(iconSnow, isDay)
	case 80, 81, 82:
		return dayNight(iconRain, isDay)
	case 85, 86:
		return dayNight(iconSnow, isDay)
	case 95, 96, 99:
		return dayNight(iconThunder, isDay)
	default: // 0 (clear) and anything newer
		return dayNight(iconClear, isDay)
	}
}

// FromQWeather maps a QWeather condition code (100–999) to an OWM code:
// 1xx clear/cloudy (15x are the night variants), 3xx rain, 4xx snow,
// 5xx fog/haze/sand, 900 hot, 901 cold, 999 unknown.
func FromQWeather(code int) string {
	switch {
	case code >= 150 && code <= 153: // starry, cloudy night, ...
		return dayNight(qweatherCloudBase(code-50), false)
	case code >= 100 && code <= 104:
		return dayNight(qweatherCloudBase(code), true)
	case code == 302 || code == 303 || code == 304:
		return dayNight(iconThunder, true) // 304 is a thunderstorm with hail
	case code == 309: // light drizzle
		return dayNight(iconDrizzle, true)
	case code >= 300 && code <= 399:
		return dayNight(iconRain, true)
	case code >= 400 && code <= 499:
		return dayNight(iconSnow, true)
	case code >= 500 && code <= 515:
		return dayNight(iconMist, true)
	default: // 900 hot, 901 cold, 999 unknown
		return dayNight(iconClear, true)
	}
}

// qweatherCloudBase splits the 100–104 clear/cloudy band.
func qweatherCloudBase(code int) string {
	switch code {
	case 101, 103: // partly cloudy, clear to partly cloudy
		return iconPartlyCloud
	case 102: // few clouds
		return iconCloud
	case 104: // overcast
		return iconOvercast
	default: // 100 sunny
		return iconClear
	}
}

// textRules map free-form condition words to an OWM code. Order is priority:
// hail and thunder win over "rain", snow over rain, and so on, because provider
// wording is often cumulative (e.g. "雷阵雨伴有冰雹").
var textRules = []struct {
	code string
	any  []string
}{
	{iconThunder, []string{"冰雹", "hail", "雷", "thunder"}},
	{iconSnow, []string{"雪", "snow", "sleet", "冻雨"}},
	{iconRain, []string{"雨", "rain", "drizzle", "shower"}},
	{iconMist, []string{"雾", "霾", "沙", "尘", "fog", "mist", "haze", "smoke", "dust", "sand", "sandstorm"}},
	{iconOvercast, []string{"阴", "overcast"}},
	{iconCloud, []string{"云", "cloud"}},
	{iconClear, []string{"晴", "clear", "sunny", "hot", "cold"}},
}

// FromText maps a provider's human-readable condition ("多云", "Light rain") to an
// OWM code. ok is false when nothing matched, which lets the caller log the
// unmapped text once at debug instead of failing the whole fetch. Text sources
// carry no day/night flag, so the day icon is used.
func FromText(text string) (string, bool) {
	needle := strings.ToLower(strings.TrimSpace(text))
	if needle == "" {
		return dayNight(iconClear, true), false
	}
	for _, rule := range textRules {
		for _, word := range rule.any {
			if strings.Contains(needle, word) {
				return dayNight(rule.code, true), true
			}
		}
	}
	return dayNight(iconClear, true), false
}
