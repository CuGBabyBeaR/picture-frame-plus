import enCore from './messages/en.core';
import zhCNCore from './messages/zh-CN.core';
// Type-only: erased at runtime, so the admin strings never enter the kiosk bundle.
import type enAdmin from './messages/en.admin';

export type MessageKey = keyof typeof enCore | keyof typeof enAdmin;
export type Vars = Record<string, string | number>;
export type Locale = 'en' | 'zh-CN';

/** Languages with a shipped dictionary, in dropdown order. Mirrors config.Languages(). */
export const LOCALES: readonly Locale[] = ['en', 'zh-CN'];

// Keys needed by the shell and the kiosk. Always resident: one small object per locale.
const CORE: Record<Locale, Record<string, string>> = {
	en: enCore,
	'zh-CN': zhCNCore
};

// Keys only the admin UI can use. Registered by #lib/i18n/admin.js, which admin and
// login routes import for its side effect; the kiosk never does, so ~440 strings stay
// out of the kiosk chunk. Registration happens during module evaluation, before any
// admin component renders, so there is no window where a key resolves to itself.
let adminDictionaries: Record<Locale, Record<string, string>> | null = null;

/** Called once by #lib/i18n/admin.js (and by the test setup). Idempotent. */
export function registerAdminMessages(dictionaries: Record<Locale, Record<string, string>>): void {
	adminDictionaries = dictionaries;
}

// A user's explicit choice from the settings UI. Overrides browser detection but
// never the server setting: a config with an explicit language is authoritative.
const STORAGE_KEY = 'picture-frame.ui-language';

// Module-level reactive locale. The app is client-only (ssr = false) with a single
// layout root, so a singleton beats threading a context through ~40 components;
// reading `current` inside t()/tp() is what makes those calls re-render on switch.
let current = $state<Locale>('en');

/** The locale in effect. Reading this inside a component makes it reactive. */
export function getLocale(): Locale {
	return current;
}

function lookup(key: string): string | undefined {
	const admin = adminDictionaries;
	if (admin) {
		const hit = admin[current]?.[key] ?? admin.en?.[key];
		if (hit !== undefined) return hit;
	}
	return CORE[current][key] ?? CORE.en[key];
}

function interpolate(raw: string, vars?: Vars): string {
	if (!vars) return raw;
	return raw.replace(/\{(\w+)\}/g, (match, name: string) =>
		Object.hasOwn(vars, name) ? String(vars[name]) : match
	);
}

/**
 * Translate a key, interpolating `{named}` placeholders.
 * Missing keys fall back to English, then to the key itself — never throws, so a
 * stale key degrades to visible text instead of breaking the kiosk.
 */
export function t(key: MessageKey, vars?: Vars): string {
	const raw = lookup(key) ?? key;
	return interpolate(raw, vars);
}

// Intl.PluralRules construction is not free on ARMv6, so keep one instance per locale.
const pluralRules = new Map<Locale, Intl.PluralRules>();

function rulesFor(locale: Locale): Intl.PluralRules {
	let rules = pluralRules.get(locale);
	if (!rules) {
		rules = new Intl.PluralRules(locale);
		pluralRules.set(locale, rules);
	}
	return rules;
}

/**
 * Plural-aware look-up: tries `<key>.<pluralCategory>` (e.g. `…one`, `…other`),
 * falls back to `<key>.other`, then to the key itself.
 */
export function tp(key: MessageKey, count: number, vars?: Vars): string {
	const form = `${key}.${rulesFor(current).select(count)}`;
	const raw =
		lookup(form) ?? lookup(`${key}.other`) ?? lookup(key) ?? key;
	return interpolate(raw, { count, ...vars });
}

function detectFromBrowser(): Locale {
	if (typeof navigator === 'undefined') return 'en';
	const tags = navigator.languages?.length ? navigator.languages : [navigator.language];
	for (const tag of tags) {
		const lower = String(tag).toLowerCase();
		if (lower === 'zh' || lower.startsWith('zh-')) return 'zh-CN';
		if (lower === 'en' || lower.startsWith('en-')) return 'en';
	}
	return 'en';
}

function readStored(): Locale | null {
	try {
		const value = localStorage.getItem(STORAGE_KEY);
		return value === 'en' || value === 'zh-CN' ? value : null;
	} catch {
		// Private mode / disabled storage: fall through to browser detection.
		return null;
	}
}

/**
 * Resolve the effective locale. Precedence: explicit server setting > stored user
 * choice > browser languages > English.
 */
export function resolveLocale(setting: string | undefined): Locale {
	if (setting === 'en' || setting === 'zh-CN') return setting;
	return readStored() ?? detectFromBrowser();
}

function apply(locale: Locale): void {
	current = locale;
	if (typeof document !== 'undefined') {
		document.documentElement.lang = locale;
	}
}

/** Apply a language without persisting it (used for the server setting and 'auto'). */
export function applyLanguageSetting(setting: string | undefined): void {
	apply(resolveLocale(setting));
}

/** Apply and persist an explicit choice made in the settings UI. */
export function setLocale(locale: Locale): void {
	apply(locale);
	try {
		localStorage.setItem(STORAGE_KEY, locale);
	} catch {
		// Non-fatal: the choice just won't survive a reload.
	}
}

/** Forget the stored choice so "match browser" really follows the browser again. */
export function clearStoredLocale(): void {
	try {
		localStorage.removeItem(STORAGE_KEY);
	} catch {
		// Non-fatal.
	}
}
