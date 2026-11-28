import { invalidate } from '$app/navigation';
import {
	apiGetConfig,
	apiGetConfigMeta,
	apiPutConfig,
	apiSystemRestart
} from '#lib/api/sdk.gen.js';
import type {
	ConfigResponseBody,
	ConfigMetaBody,
	GetConfigData,
	ConfigDtoWritable
} from '#lib/api/types.gen.js';
import { toaster } from './toaster';
import { t } from '#lib/i18n/index.js';

export type { ConfigResponseBody, ConfigMetaBody };

export async function loadConfig(
	fetch: typeof globalThis.fetch
): Promise<ConfigResponseBody | null> {
	try {
		const { data, error } = await apiGetConfig({ fetch });
		if (error) {
			toaster.error({ title: t('toast.configLoadFailed'), description: t('toast.serverError') });
			return null;
		}
		return data ?? null;
	} catch (err) {
		toaster.error({
			title: t('toast.configLoadFailed'),
			description: err instanceof Error ? err.message : t('toast.unknownError')
		});
		return null;
	}
}

export async function loadConfigMeta(
	fetch: typeof globalThis.fetch
): Promise<ConfigMetaBody | null> {
	try {
		const { data, error } = await apiGetConfigMeta({ fetch });
		if (error) {
			toaster.error({
				title: t('toast.configMetaLoadFailed'),
				description: t('toast.serverError')
			});
			return null;
		}
		return data ?? null;
	} catch (err) {
		toaster.error({
			title: t('toast.configMetaLoadFailed'),
			description: err instanceof Error ? err.message : t('toast.unknownError')
		});
		return null;
	}
}

export type SaveResult = { ok: true; restart_pending: boolean } | { ok: false; detail: string };

export async function saveConfig(cfg: ConfigResponseBody): Promise<SaveResult> {
	const body: ConfigDtoWritable & { restart_pending?: ConfigResponseBody['restart_pending'] } = cfg;
	delete body.restart_pending;

	try {
		const { data, error } = await apiPutConfig({ body });
		if (error) {
			const detail = error.detail ?? t('toast.serverError');
			return { ok: false, detail };
		}
		await invalidate('/api/config' satisfies GetConfigData['url']);
		return { ok: true, restart_pending: data?.restart_pending ?? false };
	} catch (err) {
		const detail = err instanceof Error ? err.message : t('toast.unknownError');
		toaster.error({ title: t('toast.saveFailed'), description: detail });
		return { ok: false, detail };
	}
}

export async function restartFrame(): Promise<boolean> {
	try {
		const { error } = await apiSystemRestart();
		if (error) {
			toaster.error({ title: t('toast.restartFailed'), description: t('toast.serverError') });
			return false;
		}
		return true;
	} catch (err) {
		toaster.error({
			title: t('toast.restartFailed'),
			description: err instanceof Error ? err.message : t('toast.unknownError')
		});
		return false;
	}
}
