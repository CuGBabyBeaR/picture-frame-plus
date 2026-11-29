package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

type WiFiConfig struct {
	APTimeoutMinutes    int    `toml:"ap_timeout_minutes"`
	ScanIntervalMinutes int    `toml:"scan_interval_minutes"`
	APSSID              string `toml:"ap_ssid"`
	APPassword          string `toml:"ap_password"`
}

// AuthConfig holds the admin-UI credential; empty PasswordHash disables the gate
// (opt-in). PasswordHash is bcrypt, never plaintext.
type AuthConfig struct {
	PasswordHash string `toml:"password_hash"`
}

// Known UI languages. LanguageAuto follows the browser; the explicit tags pin the
// UI to that language regardless of the browser.
const (
	LanguageAuto = "auto"
	LanguageEn   = "en"
	LanguageZhCN = "zh-CN"
)

// Languages lists the UI languages the frontend ships dictionaries for, in
// dropdown order. Keep in sync with web/src/lib/i18n (DICTIONARIES).
func Languages() []string {
	return []string{LanguageAuto, LanguageEn, LanguageZhCN}
}

// UIConfig holds presentation preferences of the admin/kiosk UI. It is separate
// from DisplayConfig.Locale, which only formats the kiosk clock and date: a frame
// can run a Chinese UI while showing English date wording, and vice versa.
type UIConfig struct {
	// Language is LanguageAuto (default) or one of the translated tags.
	Language string `toml:"language"`
}

// Config holds all runtime configuration for the application.
type Config struct {
	Addr             string          `toml:"addr"`
	LogLevel         string          `toml:"log_level"`         // "debug", "info", "warn", "error"; default "info"
	BluetoothAdapter string          `toml:"bluetooth_adapter"` // HCI device ID, e.g. "hci0" or "hci1"
	Display          DisplayConfig   `toml:"display"`
	Slideshow        SlideshowConfig `toml:"slideshow"`
	Library          LibraryConfig   `toml:"library"`
	Sensors          []SensorConfig  `toml:"sensor"`
	Weather          WeatherConfig   `toml:"weather"`
	Mqtt             MqttConfig      `toml:"mqtt"`
	WiFi             WiFiConfig      `toml:"wifi"`
	Auth             AuthConfig      `toml:"auth"`
	UI               UIConfig        `toml:"ui"`
	Updater          UpdaterConfig   `toml:"updater"`
}

// UpdaterConfig controls the in-app updater. Checking always runs; AutoUpdate
// gates only the nightly auto-apply at UpdateHour (device-local time).
type UpdaterConfig struct {
	AutoUpdate  bool   `toml:"auto_update"`
	UpdateHour  int    `toml:"update_hour"`  // local hour 0–23 for the scheduled check+apply
	GithubRepo  string `toml:"github_repo"`  // override release source for forks; empty = built-in default
	GithubToken string `toml:"github_token"` // optional auth for a private source; PF_GITHUB_TOKEN env is the fallback
}

// Known library backend names. Use these instead of string literals when
// branching on the active backend.
const (
	BackendFS       = "fs"
	BackendImmich   = "immich"
	BackendLocalDir = "localdir"
	BackendWebDAV   = "webdav"
)

// DefaultDownscaleMaxEdge reuses MAX_EDGE from web/src/lib/imageProcessing.ts:
// browser uploads have always been capped at 1920 (Full HD), so synced images
// keep the same long edge instead of inventing a second number. Anything above
// that only buys decode time on a single-core Pi while the slideshow runs.
const DefaultDownscaleMaxEdge = 1920

// LibraryConfig selects the image library backend. "fs" reads local uploads
// from Slideshow.ImagesDir; the other backends sync into
// Slideshow.ImagesDir/<backend>/ and make the Images page read-only.
type LibraryConfig struct {
	Backend string `toml:"backend"` // BackendFS (default) | BackendImmich | BackendLocalDir | BackendWebDAV
	// DownscaleMaxEdge caps the long edge (in pixels) of every image pulled from
	// a remote album; 0 keeps originals untouched. Uploads are already bounded by
	// the browser before they reach the frame, so this applies to synced sources.
	DownscaleMaxEdge int                   `toml:"downscale_max_edge"`
	Immich           ImmichLibraryConfig   `toml:"immich"`
	LocalDir         LocalDirLibraryConfig `toml:"localdir"`
	WebDAV           WebDAVLibraryConfig   `toml:"webdav"`
}

// ImmichLibraryConfig configures the Immich shared-link backend.
type ImmichLibraryConfig struct {
	ShareURL      string   `toml:"share_url"`
	SharePassword string   `toml:"share_password"`
	SyncInterval  Duration `toml:"sync_interval"`
}

// LocalDirLibraryConfig configures the mounted-folder backend: an SMB/NFS share
// mounted by the OS, scanned in place. No NAS vendor API is involved.
type LocalDirLibraryConfig struct {
	Dir       string `toml:"dir"`       // folder to scan, e.g. /mnt/nas/Photos
	Recursive bool   `toml:"recursive"` // walk subdirectories (default true)
	MaxDepth  int    `toml:"max_depth"` // deepest subdirectory level (default 4)
}

// WebDAVLibraryConfig configures the WebDAV backend: any standards-compliant
// collection (Nextcloud, Synology/WebDAV Server, rclone serve, …) reached over
// HTTP. Unlike localdir nothing has to be mounted first, so the frame can read
// a share it cannot mount itself — at the cost of downloading every photo.
type WebDAVLibraryConfig struct {
	URL      string `toml:"url"`      // collection URL, e.g. https://nas.example.com/remote.php/dav/files/me/Photos
	Username string `toml:"username"` // basic auth; empty for anonymous collections
	Password string `toml:"password"` // basic auth secret; write-only over the API
	Subdir   string `toml:"subdir"`   // optional folder below URL, e.g. "2024"
}

// MqttConfig is the broker connection shared by bridge and subscriber sources.
type MqttConfig struct {
	Broker   string           `toml:"broker"` // e.g. "tcp://192.168.1.10:1883"
	Username string           `toml:"username"`
	Password string           `toml:"password"`
	ClientID string           `toml:"client_id"`
	Bridge   MqttBridgeConfig `toml:"bridge"`
}

// MqttBridgeConfig is the outbound Home Assistant bridge.
type MqttBridgeConfig struct {
	Enabled bool `toml:"enabled"`
	// NodeID identifies this frame: HA device id, unique_id prefix, and discovery
	// group. Distinct per frame; no hardcoded MACs.
	NodeID string `toml:"node_id"`
	// BaseTopic namespaces all state, availability, and command topics.
	BaseTopic string `toml:"base_topic"`
	// DiscoveryPrefix is the HA discovery prefix (config topics only).
	DiscoveryPrefix string `toml:"discovery_prefix"`
	// StaleAfter: report a sensor offline in HA if no reading arrives within it.
	StaleAfter Duration `toml:"stale_after"`
}

// DefaultPairThreshold is the split-screen aspect-deviation factor used when none
// is configured. A value <= 1 would classify every image as an outlier.
const DefaultPairThreshold = 1.5

type SlideshowConfig struct {
	Interval  Duration `toml:"interval"`
	Randomize bool     `toml:"randomize"`
	ImagesDir string   `toml:"images_dir"`
	// SplitScreen pairs same-orientation outliers instead of cropping; PairThreshold
	// is the aspect deviation factor (>1) at which a photo counts as an outlier.
	SplitScreen   bool    `toml:"split_screen"`
	PairThreshold float64 `toml:"pair_threshold"`
}

// Known display backend names.
const (
	DisplayBackendWlopm    = "wlopm"    // full KMS DPMS via the Wayland compositor (default)
	DisplayBackendVcgencmd = "vcgencmd" // legacy fkms firmware path
)

type DisplayConfig struct {
	BlankAfter Duration `toml:"blank_after"`
	// Backend: DisplayBackendWlopm (default) or DisplayBackendVcgencmd.
	Backend string `toml:"backend"`
	// Output is the wlopm connector, e.g. "HDMI-A-1" (run `wlopm` to list);
	// required for wlopm, ignored by vcgencmd.
	Output string `toml:"output"`
	// Rotation is the counter-clockwise screen rotation in degrees
	// (0/90/180/270, wlr-randr transform semantics); wlopm only.
	Rotation int `toml:"rotation"`
	// Locale is the BCP-47 tag the kiosk formats the clock and date with; default "en-US".
	Locale string `toml:"locale"`
	// HideClockDate hides the clock and date block on the kiosk.
	HideClockDate bool `toml:"hide_clock_date"`
	// Timezone is the IANA zone for the kiosk clock and date; empty follows the browser.
	Timezone string `toml:"timezone"`
	// Labels are the owner-provided captions under the kiosk readings;
	// an empty string hides that caption.
	Labels   KioskLabelsConfig `toml:"labels"`
	Schedule ScheduleConfig    `toml:"schedule"`
}

// Location is the configured timezone, else the system's.
func (d DisplayConfig) Location() *time.Location {
	if d.Timezone == "" {
		return time.Local
	}
	loc, err := time.LoadLocation(d.Timezone)
	if err != nil {
		return time.Local
	}
	return loc
}

// ScheduleConfig holds daily "HH:MM" times in the display timezone; empty skips that half.
type ScheduleConfig struct {
	OffAt string `toml:"off_at"`
	OnAt  string `toml:"on_at"`
}

// KioskLabelsConfig holds free-text captions, owner wording, not translations.
type KioskLabelsConfig struct {
	Outside  string `toml:"outside"`
	Inside   string `toml:"inside"`
	Humidity string `toml:"humidity"`
}

// SensorConfig describes a single sensor source.
// Fields used depend on Type: see each backend's documentation.
type SensorConfig struct {
	ID   string `toml:"id"`
	Type string `toml:"type"` // "ble" | "mqtt-subscriber" | "mock"
	// Role tags this sensor's readings (e.g. "inside"); the kiosk indexes by role,
	// not device ID, so any sensor type can fill any display position.
	Role string `toml:"role"`

	// BLE
	MAC             string                 `toml:"mac"`
	AddressType     string                 `toml:"address_type"` // "random" | "public"
	Characteristics []CharacteristicConfig `toml:"characteristic"`
	PollInterval    Duration               `toml:"poll_interval"` // default 80s
	ResetAfter      Duration               `toml:"reset_after"`   // 0 disables adapter power-cycling (default)

	// MQTT-subscriber
	Topic  string `toml:"topic"`
	Kind   string `toml:"kind"`
	Parser string `toml:"parser"`
	// JSONField extracts a value by dotted path (e.g. "main.temp"); empty = raw payload.
	JSONField string `toml:"json_field"`

	// Mock
	MockReadings []MockReadingConfig `toml:"mock_reading"`
}

type MockReadingConfig struct {
	Kind  string  `toml:"kind"`
	Value float64 `toml:"value"`
	Delta float64 `toml:"delta"` // added to value after every full cycle; 0 means constant
}

type CharacteristicConfig struct {
	UUID    string `toml:"uuid"`
	Kind    string `toml:"kind"`    // "temperature" | "humidity" | "motion"
	Decoder string `toml:"decoder"` // decoder registry name
}

// Known weather providers. Each name is registered by an adapter at startup
// (internal/weather/adapter); openmeteo is the default because it needs no key.
const (
	WeatherProviderOpenMeteo = "openmeteo"
	WeatherProviderQWeather  = "qweather"
	WeatherProviderAmap      = "amap"
	WeatherProviderSojson    = "sojson"
	WeatherProviderOWM       = "openweathermap"
	WeatherProviderMock      = "mock"
)

// WeatherProviders lists the built-in weather sources in dropdown order. Keep in
// sync with internal/weather (registered names) and the frontend provider select.
func WeatherProviders() []string {
	return []string{
		WeatherProviderOpenMeteo,
		WeatherProviderQWeather,
		WeatherProviderAmap,
		WeatherProviderSojson,
		WeatherProviderOWM,
		WeatherProviderMock,
	}
}

// WeatherConfig holds one provider's credentials plus the fields shared by all
// providers. Which of APIKey/Host/CityCode/Adcode/Lat+Lon matter depends on
// Provider; the unused ones are simply ignored, so switching providers never
// destroys previously entered values.
type WeatherConfig struct {
	// Provider selects the source. Empty is resolved by Normalize so that legacy
	// configs keep working: a stored api_key implies openweathermap (the only
	// keyed provider before this option existed), anything else implies openmeteo.
	Provider     string   `toml:"provider"`
	APIKey       string   `toml:"api_key"`
	Host         string   `toml:"host"`      // QWeather account-specific API host
	CityCode     string   `toml:"city_code"` // sojson 101-prefixed city code
	Adcode       string   `toml:"adcode"`    // amap administrative district code
	Lat          float64  `toml:"lat"`
	Lon          float64  `toml:"lon"`
	PollInterval Duration `toml:"poll_interval"`
	// First retry delay after a failed poll; doubles up to PollInterval (0 = none).
	RetryInterval Duration `toml:"retry_interval"`
	Units         string   `toml:"units"` // "standard" | "metric" | "imperial"; default "metric"
}

// HasLocation reports whether a coordinate was configured. (0, 0) counts as unset:
// it is the zero value and not a plausible place to mount a frame.
func (w WeatherConfig) HasLocation() bool {
	return w.Lat != 0 || w.Lon != 0
}

// MissingFields lists the TOML keys the selected provider still needs before it
// can fetch. openmeteo needs no credentials; its (optional) location is checked
// by startup instead, so a fresh install still validates.
func (w WeatherConfig) MissingFields() []string {
	switch w.Provider {
	case WeatherProviderOWM:
		if w.APIKey == "" {
			return []string{"api_key"}
		}
	case WeatherProviderQWeather:
		var missing []string
		if w.Host == "" {
			missing = append(missing, "host")
		}
		if w.APIKey == "" {
			missing = append(missing, "api_key")
		}
		if !w.HasLocation() {
			missing = append(missing, "lat/lon")
		}
		return missing
	case WeatherProviderAmap:
		var missing []string
		if w.APIKey == "" {
			missing = append(missing, "api_key")
		}
		if w.Adcode == "" {
			missing = append(missing, "adcode")
		}
		return missing
	case WeatherProviderSojson:
		if w.CityCode == "" {
			return []string{"city_code"}
		}
	}
	return nil
}

// Duration is a time.Duration that marshals to/from a TOML string (e.g. "20m").
type Duration struct{ time.Duration }

func (d *Duration) UnmarshalText(b []byte) error {
	dur, err := time.ParseDuration(string(b))
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", string(b), err)
	}
	d.Duration = dur
	return nil
}

func (d Duration) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

// defaults returns the baseline Config applied before any file is loaded.
func defaults() Config {
	return Config{
		Addr:             ":8080",
		BluetoothAdapter: "hci0",
		Display: DisplayConfig{
			BlankAfter: Duration{20 * time.Minute},
			Backend:    DisplayBackendWlopm,
			Output:     "HDMI-A-1",
			Locale:     "en-US",
		},
		UI: UIConfig{Language: LanguageAuto},
		Slideshow: SlideshowConfig{
			Interval:      Duration{120 * time.Second},
			ImagesDir:     "images",
			Randomize:     false,
			SplitScreen:   true,
			PairThreshold: DefaultPairThreshold,
		},
		Library: LibraryConfig{
			Backend:          BackendFS,
			DownscaleMaxEdge: DefaultDownscaleMaxEdge,
			Immich:           ImmichLibraryConfig{SyncInterval: Duration{15 * time.Minute}},
			LocalDir:         LocalDirLibraryConfig{Recursive: true, MaxDepth: 4},
		},
		Weather: WeatherConfig{
			PollInterval:  Duration{10 * time.Minute},
			RetryInterval: Duration{30 * time.Second},
			Units:         "metric",
		},
		Mqtt: MqttConfig{
			ClientID: "picture-frame",
			Bridge: MqttBridgeConfig{
				NodeID:          "picture_frame",
				BaseTopic:       "picture-frame",
				DiscoveryPrefix: "homeassistant",
				StaleAfter:      Duration{10 * time.Minute},
			},
		},
		WiFi: WiFiConfig{
			APTimeoutMinutes:    3,
			ScanIntervalMinutes: 5,
			APSSID:              "PictureFrame",
		},
		// AutoUpdate on by default; the SameMajor gate keeps it to minor/patch.
		Updater: UpdaterConfig{AutoUpdate: true, UpdateHour: 2},
	}
}

// Load reads userPath then merges overridesPath on top. A missing file is
// skipped; any other read or parse error is returned.
func Load(userPath, overridesPath string) (*Config, error) {
	cfg := defaults()
	if err := loadFile(userPath, &cfg); err != nil {
		return nil, fmt.Errorf("config %s: %w", userPath, err)
	}
	if err := loadFile(overridesPath, &cfg); err != nil {
		return nil, fmt.Errorf("overrides %s: %w", overridesPath, err)
	}
	cfg.Normalize()
	return &cfg, nil
}

// Normalize trims pasted whitespace (secrets excepted) and resets unusable intervals.
func (c *Config) Normalize() {
	def := defaults()
	for _, d := range []struct{ dst, def *Duration }{
		{&c.Slideshow.Interval, &def.Slideshow.Interval},
		{&c.Weather.PollInterval, &def.Weather.PollInterval},
		{&c.Library.Immich.SyncInterval, &def.Library.Immich.SyncInterval},
	} {
		if d.dst.Duration <= 0 {
			*d.dst = *d.def
		}
	}
	for _, s := range []*string{
		&c.UI.Language,
		&c.Weather.Provider,
		&c.Weather.Host,
		&c.Weather.CityCode,
		&c.Weather.Adcode,
		&c.Library.Immich.ShareURL,
		&c.Library.LocalDir.Dir,
		&c.Library.WebDAV.URL,
		&c.Library.WebDAV.Username,
		&c.Library.WebDAV.Subdir,
		&c.Mqtt.Broker,
		&c.Mqtt.Username,
		&c.Mqtt.ClientID,
		&c.Mqtt.Bridge.NodeID,
		&c.Mqtt.Bridge.BaseTopic,
		&c.Mqtt.Bridge.DiscoveryPrefix,
	} {
		*s = strings.TrimSpace(*s)
	}
	if c.UI.Language == "" {
		c.UI.Language = LanguageAuto
	}
	// A depth of 0 means "not configured": an older client saving the config has
	// no localdir block at all. Restore the default instead of failing validation
	// on the next boot, so the fs/immich backends keep working unchanged.
	if c.Library.LocalDir.MaxDepth <= 0 {
		c.Library.LocalDir.MaxDepth = def.Library.LocalDir.MaxDepth
	}
	// Both Chinese sources are addressed by an opaque numeric code, so accept the
	// shapes users paste (a whole URL, quotes, stray spaces) and keep the code.
	c.Weather.Adcode = NormalizeAdcode(c.Weather.Adcode)
	c.Weather.CityCode = NormalizeCityCode(c.Weather.CityCode)
	c.Weather.Provider = c.Weather.ResolvedProvider()
}

// ResolvedProvider pins the provider to a concrete name. Resolving at load time
// (instead of at fetch time) keeps the running config, the saved config and the
// settings API describing the same provider, so a no-op save never looks like
// "restart needed".
//
// Inference order preserves historic behaviour:
//   - an explicit provider always wins (case-insensitively);
//   - a stored api_key meant OpenWeatherMap before provider existed, so it still does;
//   - otherwise the keyless default Open-Meteo is used.
//
// A provider without its required fields is kept as-is; Validate rejects it and
// startup skips weather rather than fetching from a half-configured source.
func (w WeatherConfig) ResolvedProvider() string {
	if w.Provider != "" {
		return strings.ToLower(w.Provider)
	}
	if w.APIKey != "" {
		return WeatherProviderOWM
	}
	return WeatherProviderOpenMeteo
}

func loadFile(path string, dst *Config) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return toml.Unmarshal(data, dst)
}
