// Public entry point for the i18n kernel. Import from '#lib/i18n/index.js'.
//
// Two dictionaries per language:
//   messages/<tag>.core.ts   — shell + kiosk, always loaded;
//   messages/<tag>.admin.ts  — /admin and /login only, registered by ./admin.js.
//
// Adding a language:
//   1. copy messages/en.core.ts and messages/en.admin.ts to <tag>.*.ts and translate;
//   2. register both in ./admin.ts and in the CORE map (state.svelte.ts);
//   3. add the tag to config.Languages() so the admin dropdown and validation agree.
// No component changes are needed.
export {
	applyLanguageSetting,
	clearStoredLocale,
	getLocale,
	LOCALES,
	registerAdminMessages,
	resolveLocale,
	setLocale,
	t,
	tp
} from './state.svelte.js';
export type { Locale, MessageKey, Vars } from './state.svelte.js';
export { formatNumber, formatRelativeSeconds } from './format.js';
