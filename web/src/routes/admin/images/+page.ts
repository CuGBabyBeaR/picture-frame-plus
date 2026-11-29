import { loadImages } from '#lib/images.js';
import { loadLibrary } from '#lib/library.js';
import { loadConfig } from '#lib/config.js';
import type { PageLoad } from './$types';

function errorMessage(result: PromiseSettledResult<unknown>): string | undefined {
	if (result.status !== 'rejected') return undefined;
	if (result.reason instanceof Error) return result.reason.message;
	return 'unknown';
}

export const load: PageLoad = async ({ fetch }) => {
	const [imagesResult, libraryResult] = await Promise.allSettled([
		loadImages(fetch),
		loadLibrary(fetch)
	]);
	const images = imagesResult.status === 'fulfilled' ? imagesResult.value : null;
	// On library load failure, return null so the UI surfaces the error and
	// disables upload/delete instead of guessing a default backend.
	const library = libraryResult.status === 'fulfilled' ? libraryResult.value : null;
	const needConfig = library?.backend === 'immich' || library?.backend === 'fs';
	const config = needConfig ? await loadConfig(fetch) : null;
	return {
		images,
		imagesError: errorMessage(imagesResult),
		library,
		libraryError: errorMessage(libraryResult),
		// Only Immich has a browsable album behind a share link; a mounted folder
		// has no equivalent, so the card shows no outbound link for localdir.
		shareUrl: library?.backend === 'immich' ? (config?.library.immich.share_url ?? null) : null,
		shuffleOn: config?.slideshow.randomize ?? false
	};
};
