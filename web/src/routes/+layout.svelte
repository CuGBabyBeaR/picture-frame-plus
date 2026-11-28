<script lang="ts">
	import { onMount } from 'svelte';
	import { applyLanguageSetting, getLocale } from '#lib/i18n/index.js';

	let { children } = $props();

	// First paint has no server config yet: resolve from the stored choice or the
	// browser. The admin and kiosk layouts re-apply the server setting once loaded.
	onMount(() => applyLanguageSetting('auto'));

	// Keep <html lang> in step so screen readers and browser translation agree.
	$effect(() => {
		document.documentElement.lang = getLocale();
	});
</script>

{@render children()}
