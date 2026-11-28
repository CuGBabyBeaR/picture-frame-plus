import type { NextChangeDto } from '#lib/api/types.gen.js';
import { t } from '#lib/i18n/index.js';

export function formatClock(hhmm: string, locale: string): string {
	const [h, m] = hhmm.split(':').map(Number);
	const at = new Date(Date.UTC(2000, 0, 1, h, m));
	const opts: Intl.DateTimeFormatOptions = { timeStyle: 'short', timeZone: 'UTC' };
	try {
		return at.toLocaleTimeString(locale || undefined, opts);
	} catch {
		// display.locale is free text in config.toml; an invalid tag throws.
		return at.toLocaleTimeString(undefined, opts);
	}
}

export function scheduleError(off: string, on: string): string | null {
	return off && off === on ? t('schedule.errorSameTime') : null;
}

export function scheduleSummary(off: string, on: string, locale: string): string {
	const offAt = off && formatClock(off, locale);
	const onAt = on && formatClock(on, locale);
	if (offAt && onAt) {
		return off > on
			? t('schedule.summaryNight', { off: offAt, on: onAt })
			: t('schedule.summaryDay', { off: offAt, on: onAt });
	}
	if (offAt) return t('schedule.summaryOffOnly', { off: offAt });
	if (onAt) return t('schedule.summaryOnOnly', { on: onAt });
	return t('schedule.summaryNone');
}

// `at` carries the frame's UTC offset, so "tomorrow" holds in any browser time zone.
export function nextChangeTime(next: NextChangeDto, locale: string, now: number): string {
	const clock = formatClock(next.time, locale);
	return frameDate(next.at, now) === next.at.slice(0, 10) ? clock : t('schedule.tomorrow', { time: clock });
}

function frameDate(at: string, now: number): string {
	const m = /([+-])(\d{2}):(\d{2})$/.exec(at);
	const offsetMin = m ? (m[1] === '-' ? -1 : 1) * (Number(m[2]) * 60 + Number(m[3])) : 0;
	return new Date(now + offsetMin * 60_000).toISOString().slice(0, 10);
}
