// Locale-aware formatting that needs no dependency: Intl objects are cached per
// locale because constructing them is measurably slow on ARMv6.

const numberFormats = new Map<string, Intl.NumberFormat>();
const relativeFormats = new Map<string, Intl.RelativeTimeFormat>();

function numberFormat(locale: string, options?: Intl.NumberFormatOptions): Intl.NumberFormat {
	const key = options ? `${locale}|${JSON.stringify(options)}` : locale;
	let formatter = numberFormats.get(key);
	if (!formatter) {
		formatter = new Intl.NumberFormat(locale, options);
		numberFormats.set(key, formatter);
	}
	return formatter;
}

/** Format a number for the UI, e.g. temperatures and counts. */
export function formatNumber(
	value: number,
	locale: string,
	options?: Intl.NumberFormatOptions
): string {
	return numberFormat(locale, options).format(value);
}

function relativeFormat(locale: string): Intl.RelativeTimeFormat {
	let formatter = relativeFormats.get(locale);
	if (!formatter) {
		formatter = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });
		relativeFormats.set(locale, formatter);
	}
	return formatter;
}

/**
 * Format a signed second offset as "3 minutes ago" / "3 分钟前".
 * Negative values are in the past, matching Intl.RelativeTimeFormat.
 * Replaces the hand-rolled `"${s}s ago"` strings that used to leak English.
 */
export function formatRelativeSeconds(seconds: number, locale: string): string {
	const formatter = relativeFormat(locale);
	const abs = Math.abs(seconds);
	if (abs < 60) return formatter.format(Math.round(seconds), 'second');
	if (abs < 3600) return formatter.format(Math.round(seconds / 60), 'minute');
	if (abs < 86400) return formatter.format(Math.round(seconds / 3600), 'hour');
	return formatter.format(Math.round(seconds / 86400), 'day');
}
