<script lang="ts">
	import type { WeatherDto } from '#lib/api/types.gen.js';
	import { DURATIONS } from '#lib/duration.js';
	import { t, type MessageKey } from '#lib/i18n/index.js';
	import SecretField from '#lib/SecretField.svelte';
	import { normalizeAdcode, normalizeCityCode, WEATHER_PROVIDERS } from '../utils';
	import DurationSlider from './DurationSlider.svelte';
	import Field from './Field.svelte';

	let {
		weather = $bindable(),
		savedWeather,
		units,
		providers,
		errors
	}: {
		weather: WeatherDto;
		savedWeather: WeatherDto;
		units: string[] | null;
		providers: string[] | null;
		errors?: {
			lat?: string;
			lon?: string;
			host?: string;
			city_code?: string;
			adcode?: string;
		};
	} = $props();

	const PROVIDER_NAME: Record<string, MessageKey> = {
		openmeteo: 'admin.settings.weather.providerName.openmeteo',
		qweather: 'admin.settings.weather.providerName.qweather',
		amap: 'admin.settings.weather.providerName.amap',
		sojson: 'admin.settings.weather.providerName.sojson',
		openweathermap: 'admin.settings.weather.providerName.openweathermap',
		mock: 'admin.settings.weather.providerName.mock'
	};

	const PROVIDER_HELP: Record<string, MessageKey> = {
		openmeteo: 'admin.settings.weather.providerHelp.openmeteo',
		qweather: 'admin.settings.weather.providerHelp.qweather',
		amap: 'admin.settings.weather.providerHelp.amap',
		sojson: 'admin.settings.weather.providerHelp.sojson',
		openweathermap: 'admin.settings.weather.providerHelp.openweathermap',
		mock: 'admin.settings.weather.providerHelp.mock'
	};

	// A provider shipped by a newer build has no label here: fall back to its id
	// rather than a raw message key, so the stored value stays recognisable.
	function providerLabel(name: string): string {
		const key = PROVIDER_NAME[name];
		return key ? t(key) : name;
	}

	// Keep the current value even when the server does not list it (config written
	// by a newer build): a select silently showing the first option would rewrite it.
	let options = $derived.by(() => {
		const list = providers?.length ? providers : [...WEATHER_PROVIDERS];
		const withCurrent = list.includes(weather.provider)
			? list
			: [...list, weather.provider].filter(Boolean);
		return [...new Set(withCurrent)];
	});

	let helpKey = $derived(PROVIDER_HELP[weather.provider]);
	let help = $derived(helpKey ? t(helpKey) : '');

	// Only the fields the selected source needs are shown; the rest keep their
	// values so switching back and forth never loses a credential.
	let showKey = $derived(['qweather', 'amap', 'openweathermap'].includes(weather.provider));
	let showLocation = $derived(
		['openmeteo', 'qweather', 'openweathermap'].includes(weather.provider)
	);
	let showHost = $derived(weather.provider === 'qweather');
	let showCityCode = $derived(weather.provider === 'sojson');
	let showAdcode = $derived(weather.provider === 'amap');

	// Codes are opaque numbers; these are the two places a user can look one up.
	const AMAP_DISTRICT_URL = 'https://lbs.amap.com/api/webservice/guide/api/district';
	const WEATHER_CN_URL = 'http://www.weather.com.cn/';
	let adcodeLinks = $derived([
		{ label: t('admin.settings.weather.adcodeLink'), href: AMAP_DISTRICT_URL }
	]);
	let cityCodeLinks = $derived([
		{ label: t('admin.settings.weather.cityCodeLink'), href: WEATHER_CN_URL }
	]);
</script>

<div class="space-y-4">
	<Field
		label={t('admin.settings.weather.provider')}
		{help}
		changed={weather.provider !== savedWeather.provider}
		onrevert={() => (weather.provider = savedWeather.provider)}
	>
		<select class="select" bind:value={weather.provider} data-testid="setting-weather-provider">
			{#each options as p (p)}
				<option value={p}>{providerLabel(p)}</option>
			{/each}
		</select>
	</Field>

	{#if showKey}
		<SecretField
			label={t('admin.settings.weather.apiKey')}
			warningText={t('admin.settings.weather.keyRemoved')}
			bind:value={weather.api_key}
			bind:isSet={weather.api_key_set}
			wasSet={savedWeather.api_key_set}
			data-testid="setting-weather-api-key"
		/>
	{/if}

	{#if showHost}
		<Field
			label={t('admin.settings.weather.host')}
			help={t('admin.settings.weather.hostHelp')}
			error={errors?.host}
			changed={weather.host !== savedWeather.host}
			onrevert={() => (weather.host = savedWeather.host)}
		>
			<input
				class="input"
				type="text"
				bind:value={weather.host}
				data-testid="setting-weather-host"
			/>
		</Field>
	{/if}

	{#if showCityCode}
		<Field
			label={t('admin.settings.weather.cityCode')}
			help={t('admin.settings.weather.cityCodeHelp')}
			error={errors?.city_code}
			links={cityCodeLinks}
			changed={weather.city_code !== savedWeather.city_code}
			onrevert={() => (weather.city_code = savedWeather.city_code)}
		>
			<!-- Pasting the city page URL is the usual path, so extract the code on blur. -->
			<input
				class="input"
				type="text"
				bind:value={weather.city_code}
				onchange={() => (weather.city_code = normalizeCityCode(weather.city_code))}
				data-testid="setting-weather-city-code"
			/>
		</Field>
	{/if}

	{#if showAdcode}
		<Field
			label={t('admin.settings.weather.adcode')}
			help={t('admin.settings.weather.adcodeHelp')}
			error={errors?.adcode}
			links={adcodeLinks}
			changed={weather.adcode !== savedWeather.adcode}
			onrevert={() => (weather.adcode = savedWeather.adcode)}
		>
			<!-- Accepts a six-digit code, a pasted URL, or a place name (resolved by the frame). -->
			<input
				class="input"
				type="text"
				bind:value={weather.adcode}
				onchange={() => (weather.adcode = normalizeAdcode(weather.adcode))}
				data-testid="setting-weather-adcode"
			/>
		</Field>
	{/if}

	<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
		{#if showLocation}
			<Field
				label={t('admin.settings.weather.latitude')}
				error={errors?.lat}
				changed={weather.lat !== savedWeather.lat}
				onrevert={() => (weather.lat = savedWeather.lat)}
			>
				<input
					class="input"
					type="number"
					step="any"
					bind:value={weather.lat}
					data-testid="setting-weather-lat"
				/>
			</Field>
			<Field
				label={t('admin.settings.weather.longitude')}
				error={errors?.lon}
				changed={weather.lon !== savedWeather.lon}
				onrevert={() => (weather.lon = savedWeather.lon)}
			>
				<input
					class="input"
					type="number"
					step="any"
					bind:value={weather.lon}
					data-testid="setting-weather-lon"
				/>
			</Field>
		{/if}
		<DurationSlider
			label={t('admin.settings.weather.pollInterval')}
			scale={DURATIONS.weatherPoll}
			testid="weather-poll"
			bind:value={weather.poll_interval}
			saved={savedWeather.poll_interval}
			changed={weather.poll_interval !== savedWeather.poll_interval}
			onrevert={() => (weather.poll_interval = savedWeather.poll_interval)}
		/>
		<DurationSlider
			label={t('admin.settings.weather.retryInterval')}
			help={t('admin.settings.weather.retryHelp')}
			scale={DURATIONS.weatherRetry}
			testid="weather-retry"
			bind:value={weather.retry_interval}
			saved={savedWeather.retry_interval}
			changed={weather.retry_interval !== savedWeather.retry_interval}
			onrevert={() => (weather.retry_interval = savedWeather.retry_interval)}
		/>
		<Field
			label={t('admin.settings.weather.units')}
			changed={weather.units !== savedWeather.units}
			onrevert={() => (weather.units = savedWeather.units)}
		>
			<select class="select" bind:value={weather.units}>
				{#each units ?? ['standard', 'metric', 'imperial'] as u (u)}
					<option value={u}>{u}</option>
				{/each}
			</select>
		</Field>
	</div>
</div>
