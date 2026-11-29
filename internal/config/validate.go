package config

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Validate checks structural invariants; backends validate external references
// (e.g. decoder names) at startup.
func (c *Config) Validate() error {
	seenID := map[string]bool{}
	// A reused overlay key means two sensors would clobber each other on the kiosk.
	keyOwner := map[string]string{}
	hasSubscriber := false
	for _, sensor := range c.Sensors {
		if sensor.ID == "" {
			return fmt.Errorf("sensor missing id")
		}
		if seenID[sensor.ID] {
			return fmt.Errorf("duplicate sensor id %q", sensor.ID)
		}
		seenID[sensor.ID] = true
		if err := sensor.validate(); err != nil {
			return fmt.Errorf("sensor %q: %w", sensor.ID, err)
		}
		if sensor.Type == "mqtt-subscriber" {
			hasSubscriber = true
		}
		roleKey := sensor.roleKey()
		for _, kind := range sensor.kinds() {
			key := overlayKey(roleKey, kind)
			if prior, ok := keyOwner[key]; ok {
				return fmt.Errorf(
					"sensors %q and %q both publish (role=%q, kind=%q); they would collide on the overlay",
					prior, sensor.ID, roleKey, kind)
			}
			keyOwner[key] = sensor.ID
		}
	}
	if err := c.Weather.validate(); err != nil {
		return fmt.Errorf("weather: %w", err)
	}
	if err := c.Mqtt.validate(hasSubscriber); err != nil {
		return fmt.Errorf("mqtt: %w", err)
	}
	if err := c.Library.validate(); err != nil {
		return fmt.Errorf("library: %w", err)
	}
	if err := c.Display.validate(); err != nil {
		return fmt.Errorf("display: %w", err)
	}
	if err := c.UI.validate(); err != nil {
		return fmt.Errorf("ui: %w", err)
	}
	if err := c.WiFi.validate(); err != nil {
		return fmt.Errorf("wifi: %w", err)
	}
	if err := c.Updater.validate(); err != nil {
		return fmt.Errorf("updater: %w", err)
	}
	if err := c.Slideshow.validate(); err != nil {
		return fmt.Errorf("slideshow: %w", err)
	}
	return nil
}

func (s SlideshowConfig) validate() error {
	// A factor <= 1 would classify every image as an outlier, pairing everything.
	if s.SplitScreen && s.PairThreshold <= 1.0 {
		return fmt.Errorf("pair_threshold must be > 1 when split_screen is enabled, got %v", s.PairThreshold)
	}
	return nil
}

// validate rejects languages the frontend has no dictionary for, so a typo fails
// at startup instead of silently rendering English. Empty means "unset" and is
// normalised to auto in Config.Normalize, so programmatic configs stay valid.
func (u UIConfig) validate() error {
	if u.Language == "" || slices.Contains(Languages(), u.Language) {
		return nil
	}
	return fmt.Errorf("language %q unsupported (allowed: %s)", u.Language, strings.Join(Languages(), ", "))
}

func (u UpdaterConfig) validate() error {
	if u.UpdateHour < 0 || u.UpdateHour > 23 {
		return fmt.Errorf("update_hour %d out of range 0–23", u.UpdateHour)
	}
	return nil
}

func (s SensorConfig) validate() error {
	switch s.Type {
	case "ble":
		if s.MAC == "" {
			return fmt.Errorf("ble sensor missing mac")
		}
		for i, char := range s.Characteristics {
			if char.UUID == "" {
				return fmt.Errorf("characteristic[%d] missing uuid", i)
			}
			if char.Kind == "" {
				return fmt.Errorf("characteristic[%d] missing kind", i)
			}
			if char.Decoder == "" {
				return fmt.Errorf("characteristic[%d] missing decoder", i)
			}
		}
	case "mqtt-subscriber":
		if s.Topic == "" {
			return fmt.Errorf("mqtt-subscriber missing topic")
		}
		if s.Kind == "" {
			return fmt.Errorf("mqtt-subscriber missing kind")
		}
		if s.Parser == "" {
			return fmt.Errorf("mqtt-subscriber missing parser")
		}
	case "mock":
		// no required fields
	case "":
		return fmt.Errorf("missing type")
	default:
		return fmt.Errorf("unknown type %q (valid: ble, mqtt-subscriber, mock)", s.Type)
	}
	return nil
}

func (w WiFiConfig) validate() error {
	if w.APSSID == "" {
		return nil
	}
	if w.APTimeoutMinutes <= 0 {
		return fmt.Errorf("ap_timeout_minutes must be positive when ap_ssid is set")
	}
	if w.ScanIntervalMinutes <= 0 {
		return fmt.Errorf("scan_interval_minutes must be positive when ap_ssid is set")
	}
	return nil
}

func (d DisplayConfig) validate() error {
	switch d.Backend {
	case "", DisplayBackendWlopm, DisplayBackendVcgencmd:
	default:
		return fmt.Errorf("unknown backend %q (valid: %s, %s)", d.Backend, DisplayBackendWlopm, DisplayBackendVcgencmd)
	}
	if d.Timezone != "" {
		if _, err := time.LoadLocation(d.Timezone); err != nil {
			return fmt.Errorf("unknown timezone %q: %w", d.Timezone, err)
		}
	}
	switch d.Rotation {
	case 0, 90, 180, 270:
	default:
		return fmt.Errorf("rotation must be 0, 90, 180 or 270, got %d", d.Rotation)
	}
	return d.Schedule.validate()
}

func (s ScheduleConfig) validate() error {
	if s.OffAt != "" {
		if _, err := ParseClock(s.OffAt); err != nil {
			return fmt.Errorf("schedule.off_at: %w", err)
		}
	}
	if s.OnAt != "" {
		if _, err := ParseClock(s.OnAt); err != nil {
			return fmt.Errorf("schedule.on_at: %w", err)
		}
	}
	if s.OffAt != "" && s.OffAt == s.OnAt {
		return fmt.Errorf("schedule: off and on times can't be the same")
	}
	return nil
}

// A downscale target below 320px is a thumbnail, not a photo; above 8192 nothing
// a frame could ever display. Both bounds keep a typo from wasting CPU silently.
const (
	minDownscaleEdge = 320
	maxDownscaleEdge = 8192
)

func (l LibraryConfig) validate() error {
	if l.DownscaleMaxEdge != 0 && (l.DownscaleMaxEdge < minDownscaleEdge || l.DownscaleMaxEdge > maxDownscaleEdge) {
		return fmt.Errorf("downscale_max_edge must be 0 (off) or %d–%d pixels, got %d",
			minDownscaleEdge, maxDownscaleEdge, l.DownscaleMaxEdge)
	}
	switch l.Backend {
	case "", BackendFS:
		return nil
	case BackendImmich:
		if l.Immich.ShareURL == "" {
			return fmt.Errorf("immich.share_url required when backend is immich")
		}
		return nil
	case BackendLocalDir:
		return l.LocalDir.validate()
	case BackendWebDAV:
		return l.WebDAV.validate()
	default:
		return fmt.Errorf("unknown backend %q (valid: %s, %s, %s, %s)",
			l.Backend, BackendFS, BackendImmich, BackendLocalDir, BackendWebDAV)
	}
}

// A picture frame never needs a folder tree deeper than this, and 0 would be
// ambiguous with "unset" once defaults are applied.
const maxLocalDirDepth = 32

func (l LocalDirLibraryConfig) validate() error {
	if strings.TrimSpace(l.Dir) == "" {
		return fmt.Errorf("localdir.dir required when backend is localdir")
	}
	if l.MaxDepth < 1 || l.MaxDepth > maxLocalDirDepth {
		return fmt.Errorf("localdir.max_depth must be 1–%d, got %d", maxLocalDirDepth, l.MaxDepth)
	}
	return nil
}

// validate rejects anything that is not a plain http(s) collection URL. The
// check runs at save time so a typo surfaces in the admin page instead of as a
// sync error every 15 minutes.
func (w WebDAVLibraryConfig) validate() error {
	raw := strings.TrimSpace(w.URL)
	if raw == "" {
		return fmt.Errorf("webdav.url required when backend is webdav")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("webdav.url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("webdav.url must be http(s), got %q", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("webdav.url missing host")
	}
	return nil
}

func (m MqttConfig) validate(hasSubscriber bool) error {
	if !m.Bridge.Enabled && !hasSubscriber {
		return nil
	}
	if m.Broker == "" {
		return fmt.Errorf("broker required (bridge enabled or mqtt-subscriber sensors present)")
	}
	if err := validateBrokerURL(m.Broker); err != nil {
		return err
	}
	if !m.Bridge.Enabled {
		return nil
	}
	switch {
	case m.Bridge.NodeID == "":
		return fmt.Errorf("bridge.node_id required when bridge enabled")
	case m.Bridge.BaseTopic == "":
		return fmt.Errorf("bridge.base_topic required when bridge enabled")
	case m.Bridge.DiscoveryPrefix == "":
		return fmt.Errorf("bridge.discovery_prefix required when bridge enabled")
	default:
		return nil
	}
}

// brokerSchemes are the transports paho can dial.
var brokerSchemes = []string{"tcp", "mqtt", "tcps", "ssl", "tls", "mqtts", "mqtt+ssl", "ws", "wss", "unix"}

// validateBrokerURL rejects what paho's AddBroker would silently drop, which
// leaves the client retrying with no servers. Mirrors AddBroker's defaulting.
func validateBrokerURL(broker string) error {
	normalized := broker
	if !strings.Contains(normalized, "://") {
		normalized = "tcp://" + normalized
	}
	u, err := url.Parse(normalized)
	if err != nil {
		return fmt.Errorf("invalid broker %q: %w", broker, err)
	}
	if !slices.Contains(brokerSchemes, u.Scheme) {
		return fmt.Errorf("invalid broker %q: unsupported scheme %q, e.g. tcp://broker:1883", broker, u.Scheme)
	}
	return nil
}

func (w WeatherConfig) validate() error {
	switch w.Units {
	case "", "standard", "metric", "imperial":
	default:
		return fmt.Errorf("invalid units %q (valid: standard, metric, imperial)", w.Units)
	}
	if w.Provider != "" && !slices.Contains(WeatherProviders(), w.Provider) {
		return fmt.Errorf("unknown provider %q (valid: %s)", w.Provider, strings.Join(WeatherProviders(), ", "))
	}
	if missing := w.MissingFields(); len(missing) > 0 {
		return fmt.Errorf("provider %q missing %s", w.Provider, strings.Join(missing, ", "))
	}
	// A bare digits string is either a mistyped code or a code for another source;
	// reject it here so the settings page can explain it. Anything else in the
	// adcode field is a place name, which the amap adapter resolves on first use.
	if w.Provider == WeatherProviderAmap && allDigits(w.Adcode) && !IsAdcode(w.Adcode) {
		return fmt.Errorf(
			"adcode %q is not a six-digit administrative code (e.g. 450100); enter a district code or a place name",
			w.Adcode)
	}
	if w.Provider == WeatherProviderSojson && !IsCityCode(w.CityCode) {
		return fmt.Errorf(
			"city_code %q must be a nine-digit 101-prefixed code (e.g. 101010100); sojson cannot resolve place names",
			w.CityCode)
	}
	return nil
}
