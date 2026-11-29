import type { ConfigResponseBody, SensorDto } from '#lib/api/types.gen.js';
import { t, type MessageKey } from '#lib/i18n/index.js';
import { scheduleError } from '#lib/schedule.js';
import {
	isAdcode,
	isCityCode,
	normalizeAdcode,
	normalizeCityCode,
	WEATHER_NEEDS,
	WEATHER_PROVIDERS
} from './utils';

// The page section (sec-<value>) an issue jumps to; all but essentials are accordion items.
export type IssueSection = 'essentials' | 'library' | 'weather' | 'mqtt' | 'sensors';

export type Issue = { section: IssueSection; message: string };

// Flat UI-ordered list for the count/jump, plus per-field maps for inline errors.
export type ValidationResult = {
	issues: Issue[];
	essentials: { schedule?: string };
	library: {
		share_url?: string;
		dir?: string;
		url?: string;
		max_depth?: string;
		downscale_max_edge?: string;
	};
	weather: {
		lat?: string;
		lon?: string;
		host?: string;
		city_code?: string;
		adcode?: string;
	};
	mqtt: { broker?: string; node_id?: string; base_topic?: string; discovery_prefix?: string };
	sensors: Record<string, string>;
};

// Mirrors the Go SensorConfig.validate() type-specific required fields.
export function sensorTypeError(s: SensorDto): string | null {
	switch (s.type) {
		case 'ble':
			return bleError(s);
		case 'mqtt-subscriber':
			return mqttSubscriberError(s);
		default:
			return null; // mock has no required fields
	}
}

function bleError(s: SensorDto): string | null {
	if (!(s.mac ?? '').trim()) return t('validation.macRequired');
	const chars = s.characteristics ?? [];
	for (let i = 0; i < chars.length; i++) {
		const c = chars[i];
		const n = i + 1;
		if (!(c.uuid ?? '').trim()) return t('validation.characteristicUuid', { n });
		if (!(c.kind ?? '').trim()) return t('validation.characteristicKind', { n });
		if (!(c.decoder ?? '').trim()) return t('validation.characteristicDecoder', { n });
	}
	return null;
}

function mqttSubscriberError(s: SensorDto): string | null {
	if (!(s.topic ?? '').trim()) return t('validation.topicRequired');
	if (!(s.kind ?? '').trim()) return t('validation.kindRequired');
	if (!(s.parser ?? '').trim()) return t('validation.parserRequired');
	return null;
}

function sensorKinds(s: SensorDto): string[] {
	const kinds: string[] = [];
	for (const c of s.characteristics ?? []) if (c.kind) kinds.push(c.kind);
	for (const r of s.mock_readings ?? []) if (r.kind) kinds.push(r.kind);
	if (s.kind) kinds.push(s.kind);
	return kinds;
}

function rangeError(v: number, lo: number, hi: number, name: string): string | null {
	if (typeof v !== 'number' || Number.isNaN(v)) return t('validation.required', { name });
	if (v < lo || v > hi) return t('validation.range', { name, lo, hi });
	return null;
}

// Keyed by sensor id for inline rendering; issue list keeps UI order.
function validateSensors(sensors: SensorDto[] | null | undefined): {
	map: Record<string, string>;
	issues: Issue[];
} {
	const map: Record<string, string> = {};
	const issues: Issue[] = [];
	const seen = new Set<string>();
	const owner = new Map<string, string>(); // "role|kind" -> sensor id
	for (const s of sensors ?? []) {
		const id = (s.id ?? '').trim();
		const msg = sensorIssue(s, id, seen, owner);
		if (!msg) continue;
		if (id) map[id] = msg;
		issues.push({
			section: 'sensors',
			message: t('validation.issueSensor', { id: id || t('validation.noId'), msg })
		});
	}
	return { map, issues };
}

function sensorIssue(
	s: SensorDto,
	id: string,
	seen: Set<string>,
	owner: Map<string, string>
): string | null {
	if (!id) return t('validation.sensorNoId');
	if (seen.has(id)) return t('validation.sensorDuplicateId', { id });
	seen.add(id);
	const typeErr = sensorTypeError(s);
	if (typeErr) return typeErr;
	const roleKey = s.role || id;
	for (const k of sensorKinds(s)) {
		const key = `${roleKey}|${k}`;
		const prior = owner.get(key);
		if (prior) return t('validation.sensorCollision', { prior, role: roleKey, kind: k });
		owner.set(key, id);
	}
	return null;
}

// Mirrors the Go config.Validate(); issues are in page order.
export function validate(cfg: ConfigResponseBody): ValidationResult {
	const result: ValidationResult = {
		issues: [],
		essentials: {},
		library: {},
		weather: {},
		mqtt: {},
		sensors: {}
	};

	const schedErr = scheduleError(cfg.display.schedule.off_at, cfg.display.schedule.on_at);
	if (schedErr) {
		result.essentials.schedule = schedErr;
		result.issues.push({
			section: 'essentials',
			message: t('validation.issueSchedule', { msg: schedErr })
		});
	}

	if (cfg.library.backend === 'immich' && !(cfg.library.immich.share_url ?? '').trim()) {
		result.library.share_url = t('validation.shareUrlRequired');
		result.issues.push({
			section: 'library',
			message: t('validation.issueLibraryShareUrl')
		});
	}

	if (cfg.library.backend === 'localdir') {
		if (!(cfg.library.localdir.dir ?? '').trim()) {
			const msg = t('validation.localDirRequired');
			result.library.dir = msg;
			result.issues.push({ section: 'library', message: t('validation.issueLibrary', { msg }) });
		}
		// Depth only matters when subfolders are walked; mirrors Go's 1-32 bound.
		if (cfg.library.localdir.recursive) {
			const depthErr = rangeError(
				cfg.library.localdir.max_depth,
				1,
				32,
				t('validation.nameMaxDepth')
			);
			if (depthErr) {
				result.library.max_depth = depthErr;
				result.issues.push({
					section: 'library',
					message: t('validation.issueLibrary', { msg: depthErr })
				});
			}
		}
	}

	if (cfg.library.backend === 'webdav') {
		// Mirrors Go WebDAVLibraryConfig.validate: a http(s) URL with a host.
		const url = (cfg.library.webdav.url ?? '').trim();
		const msg = !url
			? t('validation.webdavUrlRequired')
			: /^https?:\/\/\S+/i.test(url)
				? null
				: t('validation.webdavUrlScheme');
		if (msg) {
			result.library.url = msg;
			result.issues.push({ section: 'library', message: t('validation.issueLibrary', { msg }) });
		}
	}

	// Mirrors Go LibraryConfig.validate: 0 disables, otherwise a sane pixel range.
	const edge = cfg.library.downscale_max_edge;
	if (edge !== 0) {
		const edgeErr = rangeError(edge, 320, 8192, t('validation.nameDownscaleEdge'));
		if (edgeErr) {
			result.library.downscale_max_edge = edgeErr;
			result.issues.push({
				section: 'library',
				message: t('validation.issueLibrary', { msg: edgeErr })
			});
		}
	}

	validateWeatherProvider(cfg, result);

	const latErr = rangeError(cfg.weather.lat, -90, 90, t('validation.nameLatitude'));
	if (latErr) {
		result.weather.lat = latErr;
		result.issues.push({
			section: 'weather',
			message: t('validation.issueWeather', { msg: latErr })
		});
	}
	const lonErr = rangeError(cfg.weather.lon, -180, 180, t('validation.nameLongitude'));
	if (lonErr) {
		result.weather.lon = lonErr;
		result.issues.push({
			section: 'weather',
			message: t('validation.issueWeather', { msg: lonErr })
		});
	}

	validateMqtt(cfg, result);

	const sensors = validateSensors(cfg.sensors);
	result.sensors = sensors.map;
	result.issues.push(...sensors.issues);

	return result;
}

// Mirrors Go WeatherConfig.MissingFields(): only fields that make the server
// reject the config are required here, so the inline error matches the 422.
function validateWeatherProvider(cfg: ConfigResponseBody, result: ValidationResult) {
	const w = cfg.weather;
	const provider = w.provider as string;
	const push = (message: string, field?: keyof ValidationResult['weather']) => {
		if (field) result.weather[field] = message;
		result.issues.push({
			section: 'weather',
			message: t('validation.issueWeather', { msg: message })
		});
	};

	if (!(WEATHER_PROVIDERS as readonly string[]).includes(provider)) {
		push(t('validation.weatherProviderUnknown', { provider }));
		return;
	}

	const needs = WEATHER_NEEDS[provider] ?? {};
	// A stored key counts even though GET never echoes it back.
	const hasKey = (w.api_key ?? '').trim() !== '' || w.api_key_set;
	if (needs.key && !hasKey) push(t('validation.weatherApiKey', { provider }));
	if (needs.host && !(w.host ?? '').trim()) push(t('validation.weatherHost'), 'host');
	if (needs.cityCode) cityCodeError(w.city_code ?? '', push);
	if (needs.adcode) adcodeError(w.adcode ?? '', push);
	// (0, 0) means "not configured" on the server side too.
	if (needs.location && !w.lat && !w.lon) push(t('validation.weatherLocation'), 'lat');
}

type WeatherPush = (message: string, field?: keyof ValidationResult['weather']) => void;

// sojson has no geocoder, so unlike amap a place name cannot be accepted here.
function cityCodeError(raw: string, push: WeatherPush) {
	const code = normalizeCityCode(raw);
	if (!code) return push(t('validation.weatherCityCode'), 'city_code');
	if (!isCityCode(code)) push(t('validation.weatherCityCodeFormat'), 'city_code');
}

// A place name is accepted (the adapter resolves it); only a bare digits string
// that is not a real code is rejected, exactly like the Go side.
function adcodeError(raw: string, push: WeatherPush) {
	const trimmed = raw.trim();
	const code = normalizeAdcode(trimmed);
	if (!trimmed) return push(t('validation.weatherAdcode'), 'adcode');
	if (/^\d+$/.test(code) && !isAdcode(code)) {
		push(t('validation.weatherAdcodeFormat', { value: code }), 'adcode');
	}
}

function validateMqtt(cfg: ConfigResponseBody, result: ValidationResult) {
	const hasSubscriber = (cfg.sensors ?? []).some((s) => s.type === 'mqtt-subscriber');
	const bridgeEnabled = cfg.mqtt.bridge.enabled;
	if ((bridgeEnabled || hasSubscriber) && !cfg.mqtt.broker.trim()) {
		result.mqtt.broker = bridgeEnabled
			? t('validation.brokerRequiredBridge')
			: t('validation.brokerRequiredSensor');
		result.issues.push({
			section: 'mqtt',
			message: t('validation.issueMqttBrokerRequired')
		});
	} else if (!brokerSchemeValid(cfg.mqtt.broker)) {
		result.mqtt.broker = t('validation.brokerScheme');
		result.issues.push({
			section: 'mqtt',
			message: t('validation.issueMqttBrokerInvalid')
		});
	}
	if (!bridgeEnabled) return;
	const required: [keyof ValidationResult['mqtt'], string, MessageKey, MessageKey][] = [
		[
			'node_id',
			cfg.mqtt.bridge.node_id,
			'admin.settings.mqtt.nodeId',
			'validation.issueMqttNodeId'
		],
		[
			'base_topic',
			cfg.mqtt.bridge.base_topic,
			'admin.settings.mqtt.baseTopic',
			'validation.issueMqttBaseTopic'
		],
		[
			'discovery_prefix',
			cfg.mqtt.bridge.discovery_prefix,
			'admin.settings.mqtt.discoveryPrefix',
			'validation.issueMqttDiscoveryPrefix'
		]
	];
	for (const [field, value, labelKey, issueKey] of required) {
		if (value.trim()) continue;
		const label = t(labelKey);
		result.mqtt[field] = t('validation.fieldRequiredBridge', { label });
		result.issues.push({ section: 'mqtt', message: t(issueKey) });
	}
}

// Mirrors the Go brokerSchemes; a scheme-less broker defaults to tcp.
const BROKER_SCHEMES = [
	'tcp',
	'mqtt',
	'tcps',
	'ssl',
	'tls',
	'mqtts',
	'mqtt+ssl',
	'ws',
	'wss',
	'unix'
];

function brokerSchemeValid(broker: string): boolean {
	const [scheme, rest] = broker.trim().split('://', 2);
	return rest === undefined || BROKER_SCHEMES.includes(scheme.toLowerCase());
}

// Maps a backend 422 detail ("<section>: <msg>") to the section to open.
export function sectionFromDetail(detail: string): IssueSection | 'display' | null {
	const prefix = detail.split(':', 1)[0].trim().toLowerCase();
	if (prefix.startsWith('library')) return 'library';
	if (prefix.startsWith('weather')) return 'weather';
	if (prefix.startsWith('mqtt')) return 'mqtt';
	if (prefix.startsWith('sensor')) return 'sensors';
	// The schedule is a display setting but lives in Essentials.
	if (prefix.startsWith('display')) return detail.includes('schedule') ? 'essentials' : 'display';
	return null;
}
