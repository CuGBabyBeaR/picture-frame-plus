<script lang="ts">
	import SearchCombobox from './SearchCombobox.svelte';
	import { timezoneOffsetLabel } from '#lib/helpers.js';
	import { t } from '#lib/i18n/index.js';

	let {
		value = $bindable(),
		placeholder = undefined
	}: { value: string; placeholder?: string } = $props();

	// Empty value follows the device; the sentinel item lets the user clear back to it.
	const zones =
		typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : [];
	const items = $derived([
		{ value: '', label: t('net.browserDefault') },
		...zones.map((tz) => ({ value: tz, label: tz }))
	]);
</script>

<SearchCombobox
	bind:value
	placeholder={placeholder ?? t('net.browserDefault')}
	{items}
	inputTestId="setting-timezone"
	searchLabel={t('net.showTimeZones')}
>
	{#snippet itemContent(item)}
		{@const offset = item.value ? timezoneOffsetLabel(item.value) : ''}
		{item.label}
		{#if offset}<span class="text-surface-500 ml-1 text-xs">({offset})</span>{/if}
	{/snippet}
</SearchCombobox>
