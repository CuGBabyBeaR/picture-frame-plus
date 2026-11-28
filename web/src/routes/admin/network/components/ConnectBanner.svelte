<script module lang="ts">
	export type ConnectPhase = 'connecting' | 'success' | 'error' | 'unconfirmed';
	export type ConnectBannerState = {
		ssid: string;
		phase: ConnectPhase;
		message?: string;
		known: boolean;
		startedAt: number;
	};
</script>

<script lang="ts">
	import { WifiIcon, WifiOffIcon, RefreshCwIcon } from '@lucide/svelte';
	import { t } from '#lib/i18n/index.js';

	let {
		banner,
		hostname,
		ondismiss
	}: { banner: Omit<ConnectBannerState, 'startedAt'>; hostname?: string; ondismiss: () => void } =
		$props();

	function bannerClass(phase: ConnectPhase): string {
		if (phase === 'success') return 'preset-tonal-success';
		if (phase === 'error') return 'preset-tonal-error';
		if (phase === 'connecting') return 'preset-tonal-warning';
		return 'preset-tonal-surface';
	}
</script>

<div
	class="card {bannerClass(banner.phase)} reveal flex items-start gap-3 p-4"
	data-testid="wifi-banner"
>
	{#if banner.phase === 'connecting'}
		<RefreshCwIcon class="mt-0.5 size-5 shrink-0 animate-spin" />
	{:else if banner.phase === 'success'}
		<WifiIcon class="mt-0.5 size-5 shrink-0" />
	{:else}
		<WifiOffIcon class="mt-0.5 size-5 shrink-0" />
	{/if}
	<div class="min-w-0 flex-1">
		{#if banner.phase === 'connecting'}
			<p class="font-medium">{t('admin.network.connectingTo', { ssid: banner.ssid })}</p>
			<p class="text-sm opacity-80">{t('admin.network.connectWait')}</p>
		{:else if banner.phase === 'success'}
			<p class="font-medium">{t('admin.network.connectedTo', { ssid: banner.ssid })}</p>
		{:else if banner.phase === 'error'}
			<p class="font-medium">{t('admin.network.connectFailed', { ssid: banner.ssid })}</p>
			{#if banner.known}
				<p class="text-sm opacity-80">
					{t('admin.network.passwordChangedHint')}
				</p>
			{:else}
				<p class="text-sm opacity-80">
					{banner.message ?? t('admin.network.checkPassword')}
				</p>
			{/if}
		{:else}
			<p class="font-medium">{t('admin.network.stillTrying', { ssid: banner.ssid })}</p>
			<p class="text-sm opacity-80">
				{t('admin.network.movedHint', { hostname: hostname ?? '' })}
			</p>
		{/if}
	</div>
	{#if banner.phase !== 'connecting'}
		<button class="btn btn-sm preset-tonal shrink-0" onclick={ondismiss}
			>{t('admin.network.dismiss')}</button
		>
	{/if}
</div>
