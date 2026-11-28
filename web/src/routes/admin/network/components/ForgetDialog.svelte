<script lang="ts">
	import ConfirmDialog from '#lib/ConfirmDialog.svelte';
	import { t } from '#lib/i18n/index.js';

	let {
		target,
		outcome,
		onconfirm,
		oncancel
	}: {
		target: { ssid: string; active: boolean };
		outcome: string;
		onconfirm: () => void;
		oncancel: () => void;
	} = $props();
</script>

<ConfirmDialog
	open
	title={t('admin.network.forgetTitle', { ssid: target.ssid })}
	confirmLabel={t('admin.network.forget')}
	dialogTestid="wifi-forget-dialog"
	confirmTestid="wifi-forget-confirm"
	{onconfirm}
	onclose={oncancel}
>
	{#if target.active}
		<span class="text-warning-700-300">
			{t('admin.network.forgetActiveBody')}
			{outcome}
		</span>
	{:else}
		<span class="opacity-80">{t('admin.network.forgetBody')}</span>
	{/if}
</ConfirmDialog>
