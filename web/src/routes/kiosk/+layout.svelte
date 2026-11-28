<script lang="ts">
	import './layout.css';
	import { SSESubscriber, setSSEContext } from '#lib/sse.svelte.js';
	import { applyLanguageSetting } from '#lib/i18n/index.js';

	const sse = new SSESubscriber();
	setSSEContext(sse);

	// The frame's configured UI language is authoritative; 'auto' falls back to the
	// stored choice, then the browser. Runs when the payload arrives and when the
	// operator changes the setting — never per frame, and never per minute tick.
	$effect(() => {
		const setting = sse.kiosk?.language;
		if (setting) applyLanguageSetting(setting);
	});

	let { children } = $props();
</script>

{@render children()}
