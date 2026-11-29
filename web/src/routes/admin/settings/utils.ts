import type { ConfigMetaBody, ConfigResponseBody, SensorDto } from '#lib/api/types.gen.js';
import { MAX_EDGE } from '#lib/imageProcessing.js';

// structural equality for draft-vs-saved dirty checks
export const eq = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

// hasMotionSensor reports whether any configured sensor publishes a motion kind.
// Idle-blank only auto-wakes on a motion event, so without one the screen blanks
// and never wakes, the UI disables blank_after in that case.
export function hasMotionSensor(sensors: SensorDto[] | null | undefined): boolean {
	return (sensors ?? []).some((s) => {
		if (s.kind === 'motion') return true;
		if (s.characteristics?.some((c) => c.kind === 'motion')) return true;
		return s.mock_readings?.some((r) => r.kind === 'motion') ?? false;
	});
}

// Mirrors config.WeatherProviders(). The server ships the authoritative list in
// GET /api/config/meta; this is the offline fallback for the dropdown and for
// validating a config that was written by a different build.
export const WEATHER_PROVIDERS = [
	'openmeteo',
	'qweather',
	'amap',
	'sojson',
	'openweathermap',
	'mock'
] as const;

export type WeatherProvider = (typeof WEATHER_PROVIDERS)[number];

// Which fields a source needs, mirroring Go WeatherConfig.MissingFields() so the
// inline error fires before the round trip instead of after a 422.
export type WeatherNeeds = {
	key?: boolean;
	host?: boolean;
	cityCode?: boolean;
	adcode?: boolean;
	location?: boolean;
};

export const WEATHER_NEEDS: Record<string, WeatherNeeds> = {
	openmeteo: {}, // location is optional: without it weather simply stays off
	qweather: { key: true, host: true, location: true },
	amap: { key: true, adcode: true },
	sojson: { cityCode: true },
	openweathermap: { key: true },
	mock: {}
};

// Two-digit province prefixes of the GB/T 2260 administrative codes, mirroring
// config.amapProvincePrefixes. A prefix check catches a pasted postal code or
// phone number without a round trip.
const PROVINCE_PREFIXES = new Set(
	(
		'11 12 13 14 15 21 22 23 31 32 33 34 35 36 37 41 42 43 44 45 46 ' +
		'50 51 52 53 54 61 62 63 64 65 71 81 82'
	).split(' ')
);

const digitsOnly = (s: string) => s !== '' && /^\d+$/.test(s);

/** Mirrors config.IsAdcode: six digits with a real province prefix. */
export function isAdcode(s: string): boolean {
	return s.length === 6 && digitsOnly(s) && PROVINCE_PREFIXES.has(s.slice(0, 2));
}

/** Mirrors config.IsCityCode: nine digits starting with 101. */
export function isCityCode(s: string): boolean {
	return s.length === 9 && s.startsWith('101') && digitsOnly(s);
}

/**
 * Mirrors config.NormalizeAdcode: pull a six-digit code out of pasted text (a
 * whole URL works), but never rewrite a bare digits string — a typo has to
 * surface as a validation error rather than become some other district.
 */
export function normalizeAdcode(raw: string): string {
	const s = raw.trim();
	if (s === '' || digitsOnly(s)) return s;
	for (let i = 0; i + 6 <= s.length; i++) {
		const candidate = s.slice(i, i + 6);
		if (isAdcode(candidate)) return candidate;
	}
	return s; // no code embedded: keep it as a place name
}

/** Mirrors config.NormalizeCityCode, including weather.com.cn city-page URLs. */
export function normalizeCityCode(raw: string): string {
	const s = raw.trim();
	if (s === '' || digitsOnly(s)) return s;
	return s.match(/101\d{6}/)?.[0] ?? s;
}

export function createEmptyConfig(): ConfigResponseBody {
	return {
		log_level: 'info',
		bluetooth_adapter: 'hci0',
		// Interface language, independent of display.locale (clock formatting).
		ui: { language: 'auto' },
		display: {
			blank_after: '20m',
			backend: 'wlopm',
			output: 'HDMI-A-1',
			rotation: 0,
			locale: 'en-US',
			hide_clock_date: false,
			timezone: '',
			labels: { outside: '', inside: '', humidity: '' },
			schedule: { off_at: '', on_at: '' }
		},
		slideshow: { interval: '2m', randomize: false, split_screen: true, images_dir: 'images' },
		library: {
			backend: 'fs',
			// config.DefaultDownscaleMaxEdge mirrors MAX_EDGE: one Full HD long edge
			// for browser uploads and synced images alike.
			downscale_max_edge: MAX_EDGE,
			immich: {
				share_url: '',
				share_password: '',
				share_password_set: false,
				sync_interval: '15m'
			},
			localdir: { dir: '', recursive: true, max_depth: 4 },
			webdav: { url: '', username: '', password: '', password_set: false, subdir: '' }
		},
		sensors: [],
		weather: {
			// Keyless default: the server enables weather once lat/lon are set.
			provider: 'openmeteo',
			api_key: '',
			api_key_set: false,
			host: '',
			city_code: '',
			adcode: '',
			lat: 0,
			lon: 0,
			poll_interval: '10m',
			retry_interval: '30s',
			units: 'metric'
		},
		mqtt: {
			broker: '',
			username: '',
			password: '',
			password_set: false,
			client_id: 'picture-frame',
			bridge: {
				enabled: false,
				node_id: 'picture_frame',
				base_topic: 'picture-frame',
				discovery_prefix: 'homeassistant',
				stale_after: '10m'
			}
		},
		updater: {
			auto_update: false,
			update_hour: 2,
			github_repo: '',
			github_token: '',
			github_token_set: false
		},
		restart_pending: false
	};
}

// Empty option lists for the settings <select>s, used until /api/config/meta loads.
export function createEmptyMeta(): ConfigMetaBody {
	return {
		decoders: [],
		kinds: [],
		units: [],
		backends: [],
		languages: [],
		weather_providers: [],
		sensor_types: [],
		address_types: [],
		log_levels: []
	};
}

// Strips server-derived fields before dirty comparison.
export function configPayload(c: ConfigResponseBody): Partial<ConfigResponseBody> {
	const temp: Partial<ConfigResponseBody> = { ...c };
	delete temp.restart_pending;
	return temp;
}
