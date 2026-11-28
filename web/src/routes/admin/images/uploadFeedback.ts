import type { BulkUploadResult } from '#lib/images.js';
import { t, tp } from '#lib/i18n/index.js';

// Matches the toaster's method names, so a caller can pick one by type.
export interface ToastMessage {
	type: 'success' | 'info' | 'warning' | 'error';
	title: string;
	description?: string;
}

// Zag's rejection shape, narrowed to the part we read.
export interface RejectedFile {
	errors: string[];
}

const namedFailureLimit = 3;

// Resolved per call so the message reflects the language in effect right now.
function photoCount(n: number): string {
	return tp('upload.photoCount', n);
}

function failedList(names: string[]): string {
	if (names.length <= namedFailureLimit) return names.join(', ');
	const named = names.slice(0, namedFailureLimit).join(', ');
	return t('upload.moreNames', { named, count: names.length - namedFailureLimit });
}

export function bulkUploadMessage(result: BulkUploadResult): ToastMessage {
	if (result.outcome === 'unreachable') {
		return {
			type: 'error',
			title: t('upload.frameStoppedTitle'),
			description: t('upload.frameStoppedBody', { added: photoCount(result.added) })
		};
	}
	if (result.outcome === 'stopped') {
		return {
			type: 'info',
			title: t('upload.stoppedTitle', { added: photoCount(result.added) })
		};
	}
	if (result.failed.length > 0) {
		return {
			type: 'warning',
			title: t('upload.addedTitle', { added: photoCount(result.added) }),
			description: t('upload.failedBody', { names: failedList(result.failed) })
		};
	}
	return { type: 'success', title: t('upload.addedTitle', { added: photoCount(result.added) }) };
}

export function rejectedFilesMessage(rejected: RejectedFile[], maxFiles: number): ToastMessage {
	// The cap leads: going over it makes the file input reject the whole selection,
	// so nothing at all was added.
	if (rejected.some((file) => file.errors.includes('TOO_MANY_FILES'))) {
		return {
			type: 'warning',
			title: t('upload.tooManyTitle', { max: maxFiles }),
			description: t('upload.tooManyBody')
		};
	}
	return {
		type: 'warning',
		title: t('upload.someLeftOutTitle'),
		description: t('upload.someLeftOutBody')
	};
}
