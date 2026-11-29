<script lang="ts">
	import type { PageProps } from './$types';
	import { onMount } from 'svelte';
	import { Switch } from '@skeletonlabs/skeleton-svelte';
	import {
		WifiIcon,
		WifiOffIcon,
		EthernetPortIcon,
		CloudSunIcon,
		RadioIcon,
		ImagesIcon,
		CloudAlertIcon,
		MonitorIcon,
		ServerIcon,
		RotateCcwIcon,
		RotateCwIcon,
		PowerIcon,
		InfoIcon
	} from '@lucide/svelte';
	import { resolve } from '$app/paths';
	import { isSensorStale } from '#lib/helpers.js';
	import { formatDuration } from '#lib/duration.js';
	import { screenReason, setScreen } from '#lib/screen.js';
	import { networkTile } from '#lib/wifi.js';
	import { getSSEContext } from '#lib/sse.svelte.js';
	import { t, tp } from '#lib/i18n/index.js';
	import NowPlaying from './components/NowPlaying.svelte';
	import StatTile from './components/StatTile.svelte';
	import SensorReadings from './components/SensorReadings.svelte';
	import AboutModal from './components/AboutModal.svelte';
	import UpdatePanel from './components/UpdatePanel.svelte';
	import RestartConfirmDialog from './settings/components/RestartConfirmDialog.svelte';
	import PowerConfirmDialog from './components/PowerConfirmDialog.svelte';
	import type { PowerAction } from '#lib/power.js';

	let { data }: PageProps = $props();
	const sse = getSSEContext();

	let now = $state(Date.now());
	onMount(() => {
		const id = setInterval(() => (now = Date.now()), 1_000);
		return () => clearInterval(id);
	});

	// Live screen state comes from SSE; data.screen is the pre-connect fallback. The
	// toggle sets intent (auto vs forced-off); live power also moves on idle-blank.
	const screenAuto = $derived(sse.screen?.auto ?? data.screen?.auto ?? true);
	const screenLiveOn = $derived(sse.screen?.on ?? data.screen?.state === 'on');
	let toggleScreenBusy = $state(false);
	let showRestartDialog = $state(false);
	let showAbout = $state(false);
	let powerAction: PowerAction | null = $state(null);
	// False unless the polkit rule permits the action, so a frame installed before
	// the rule shipped shows nothing to press.
	const canReboot = $derived(data.system?.canReboot ?? false);
	const canPowerOff = $derived(data.system?.canPowerOff ?? false);

	const version = $derived(data.system?.version ?? data.update?.current ?? '—');

	const nextChange = $derived(
		sse.screen ? (sse.screen.next_change ?? null) : (data.screen?.next_change ?? null)
	);
	const locale = $derived(data.config?.display.locale ?? '');

	async function handleToggle(checked: boolean) {
		toggleScreenBusy = true;
		await setScreen(checked);
		toggleScreenBusy = false;
	}

	const iconFor = { wifi: WifiIcon, 'wifi-off': WifiOffIcon, ethernet: EthernetPortIcon };
	const wifi = $derived(networkTile(data.wifi));
	const wifiIcon = $derived(iconFor[wifi.icon]);

	const weather = $derived.by(() => {
		const w = sse.weather;
		if (!w) return { value: t('admin.dashboard.noData') };
		return {
			value: `${w.temp.toFixed(1)} °C`,
			sub: t('admin.dashboard.humidity', { value: w.humidity.toFixed(0) })
		};
	});

	const sensorCount = $derived(Object.keys(sse.sensors).length);
	const staleCount = $derived(
		Object.values(sse.sensors).filter((s) => isSensorStale(s.timestamp)).length
	);
	function sensorSub(count: number, stale: number): string {
		if (count === 0) return t('admin.dashboard.sensorsNone');
		if (stale > 0) return tp('admin.dashboard.sensorsStale', stale, { count: stale });
		return t('admin.dashboard.sensorsFresh');
	}

	const libraryValue = $derived.by(() => {
		switch (data.config?.library.backend) {
			case 'immich':
				return 'Immich';
			case 'webdav':
				return 'WebDAV';
			case 'localdir':
				return t('admin.dashboard.libraryLocalDir');
			default:
				return t('admin.dashboard.libraryLocal');
		}
	});
	// Flag a failing remote sync on the dashboard.
	const librarySyncIssue = $derived(Boolean(data.library?.sync?.last_error));
	const restartPending = $derived(data.config?.restart_pending ?? false);
	const uptime = $derived(data.system ? formatDuration(data.system.uptime, 'just now') : '—');
	const cpuTemp = $derived(
		data.system?.cpuTempC != null ? `${data.system.cpuTempC.toFixed(1)} °C` : '—'
	);
	const memory = $derived(
		data.system?.memUsedPct != null ? `${Math.round(data.system.memUsedPct)}%` : '—'
	);
	const systemUptime = $derived(
		data.system?.systemUptime ? formatDuration(data.system.systemUptime, 'just now') : '—'
	);
	function powerLabel(undervoltage: boolean | undefined): string {
		if (undervoltage === undefined) return '—';
		return undervoltage ? t('admin.dashboard.undervoltage') : t('common.ok');
	}
	const power = $derived(powerLabel(data.system?.undervoltage));
</script>

<div class="mx-auto max-w-3xl space-y-6">
	{#if showRestartDialog}
		<RestartConfirmDialog oncancel={() => (showRestartDialog = false)} />
	{/if}

	{#if powerAction}
		<PowerConfirmDialog action={powerAction} onclose={() => (powerAction = null)} />
	{/if}

	<AboutModal
		open={showAbout}
		current={version}
		platform={data.update?.platform ?? '—'}
		lastCheck={data.update?.last_check}
		onclose={() => (showAbout = false)}
	/>

	<header class="space-y-1">
		<h1 class="h2" data-testid="dashboard-heading">{t('admin.dashboard.title')}</h1>
		<p class="text-surface-500-400 text-sm">{t('admin.dashboard.subtitle')}</p>
	</header>

	<!-- Surfaces itself only when an update is available or was just rolled back -->
	<UpdatePanel status={data.update ?? null} />

	<!-- Photo beside tiles + screen on desktop, stacked on mobile -->
	<div class="grid gap-3 md:grid-cols-2">
		<NowPlaying
			image={sse.image}
			aspect={sse.screenAspect}
			interval={data.config?.slideshow.interval ?? ''}
			shuffle={data.config?.slideshow.randomize ?? false}
		/>

		<div class="flex flex-col gap-3 md:h-full">
			<div class="reveal order-2 grid grid-cols-2 gap-3 delay-75 md:order-1">
				<StatTile
					label={wifi.label}
					value={wifi.value}
					sub={wifi.sub}
					Icon={wifiIcon}
					tone={wifi.tone}
					href={resolve('admin/network')}
					data-testid="tile-network"
				/>
				<StatTile
					label={t('admin.dashboard.weather')}
					value={weather.value}
					sub={weather.sub}
					Icon={CloudSunIcon}
					data-testid="tile-weather"
				/>
				<StatTile
					label={t('admin.dashboard.sensors')}
					value={String(sensorCount)}
					sub={sensorSub(sensorCount, staleCount)}
					Icon={RadioIcon}
					tone={staleCount > 0 ? 'warning' : 'primary'}
					data-testid="tile-sensors"
				/>
				<StatTile
					label={t('admin.dashboard.library')}
					value={libraryValue}
					sub={librarySyncIssue ? t('admin.dashboard.syncIssue') : undefined}
					Icon={librarySyncIssue ? CloudAlertIcon : ImagesIcon}
					tone={librarySyncIssue ? 'warning' : 'primary'}
					href={resolve('admin/images')}
					data-testid="tile-library"
				/>
			</div>

			<div
				class="card bg-surface-100-900 reveal order-1 flex flex-1 flex-col p-6 delay-150 md:order-2"
			>
				{#if data.screen === null && sse.screen === null}
					<p class="text-error-500">
						{t('admin.dashboard.screenLoadFailed', { error: data.screenError })}
					</p>
				{:else}
					<div class="flex flex-1 items-center justify-between gap-4">
						<div class="flex items-center gap-3">
							<MonitorIcon
								class="{screenLiveOn ? 'text-success-500' : 'text-surface-500'} size-7 shrink-0"
							/>
							<div>
								<p class="font-medium" data-testid="screen-status">
									{screenLiveOn ? t('admin.dashboard.screenOn') : t('admin.dashboard.screenOff')}
								</p>
								<p class="text-surface-500-400 text-sm" data-testid="screen-reason">
									{screenReason(screenAuto, screenLiveOn, nextChange, locale, now)}
								</p>
							</div>
						</div>
						<Switch
							checked={screenAuto}
							disabled={toggleScreenBusy}
							onCheckedChange={({ checked }) => handleToggle(checked)}
							data-testid="screen-switch"
						>
							<Switch.HiddenInput />
							<Switch.Control><Switch.Thumb /></Switch.Control>
							<Switch.Label>{screenAuto ? t('common.auto') : t('common.off')}</Switch.Label>
						</Switch>
					</div>
				{/if}
			</div>
		</div>
	</div>

	<div class="reveal space-y-3 delay-200">
		<div class="flex items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<RadioIcon class="text-primary-500 size-5" />
				<h2 class="h4">{t('admin.dashboard.sensorReadings')}</h2>
			</div>
			{#if staleCount > 0}
				<span class="badge preset-tonal-error text-xs">
					{tp('admin.dashboard.sensorsStale', staleCount, { count: staleCount })}
				</span>
			{/if}
		</div>
		{#if sensorCount === 0}
			<p class="text-surface-500-400">{t('admin.dashboard.sensorsEmpty')}</p>
		{:else}
			<SensorReadings sensors={sse.sensors} {now} />
		{/if}
	</div>

	<div class="card bg-surface-100-900 reveal space-y-4 p-6 delay-300">
		<div class="flex items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<ServerIcon class="text-primary-500 size-5" />
				<h2 class="h4">{t('admin.dashboard.system')}</h2>
			</div>
			<div class="flex flex-wrap items-center justify-end gap-2">
				<button
					class="btn btn-sm preset-tonal-surface flex items-center gap-1.5"
					data-testid="dashboard-restart"
					onclick={() => (showRestartDialog = true)}
				>
					<RotateCcwIcon class="text-error-500 size-4" />
					{t('common.restart')}
				</button>
				{#if canReboot}
					<button
						class="btn btn-sm preset-tonal-surface flex items-center gap-1.5"
						data-testid="dashboard-reboot"
						onclick={() => (powerAction = 'reboot')}
					>
						<RotateCwIcon class="text-error-500 size-4" />
						{t('common.reboot')}
					</button>
				{/if}
				{#if canPowerOff}
					<button
						class="btn btn-sm preset-tonal-surface flex items-center gap-1.5"
						data-testid="dashboard-shutdown"
						onclick={() => (powerAction = 'shutdown')}
					>
						<PowerIcon class="text-error-500 size-4" />
						{t('common.shutdown')}
					</button>
				{/if}
			</div>
		</div>

		<dl class="grid grid-cols-2 gap-x-4 gap-y-3 text-sm sm:grid-cols-4">
			<div>
				<dt class="text-surface-500-400 text-xs">{t('admin.dashboard.version')}</dt>
				<dd>
					<button
						type="button"
						title={t('admin.dashboard.about')}
						class="group hover:text-primary-500 inline-flex max-w-full items-center gap-1 font-medium"
						onclick={() => (showAbout = true)}
						data-testid="dashboard-version"
					>
						<span class="truncate">{version}</span>
						<InfoIcon class="text-surface-400-500 group-hover:text-primary-500 size-3.5 shrink-0" />
					</button>
				</dd>
			</div>
			<div>
				<dt class="text-surface-500-400 text-xs">{t('admin.dashboard.uptime')}</dt>
				<dd class="truncate font-medium" data-testid="system-uptime">{uptime}</dd>
			</div>
			<div>
				<dt class="text-surface-500-400 text-xs">{t('admin.dashboard.hostname')}</dt>
				<dd class="truncate font-medium" data-testid="system-hostname">
					{data.system?.hostname || '—'}
				</dd>
			</div>
			<div>
				<dt class="text-surface-500-400 text-xs">{t('admin.dashboard.ipAddress')}</dt>
				<dd class="truncate font-medium">{data.system?.ip || '—'}</dd>
			</div>
			<div>
				<dt class="text-surface-500-400 text-xs">{t('admin.dashboard.cpuTemp')}</dt>
				<dd class="truncate font-medium" data-testid="system-cpu-temp">{cpuTemp}</dd>
			</div>
			<div>
				<dt class="text-surface-500-400 text-xs">{t('admin.dashboard.memory')}</dt>
				<dd class="truncate font-medium" data-testid="system-memory">{memory}</dd>
			</div>
			<div>
				<dt class="text-surface-500-400 text-xs">{t('admin.dashboard.systemUptime')}</dt>
				<dd class="truncate font-medium" data-testid="system-uptime-system">{systemUptime}</dd>
			</div>
			<div>
				<dt class="text-surface-500-400 text-xs">{t('admin.dashboard.power')}</dt>
				<dd class="truncate font-medium" data-testid="system-undervoltage">{power}</dd>
			</div>
		</dl>

		{#if restartPending}
			<p class="text-warning-600-400 text-sm">{t('admin.dashboard.restartPending')}</p>
		{/if}
	</div>
</div>
