<script lang="ts">
	import type { DisplayDto } from '#lib/api/types.gen.js';
	import { t } from '#lib/i18n/index.js';
	import Field from './Field.svelte';
	import DeviceCombobox from './DeviceCombobox.svelte';

	let {
		display = $bindable(),
		savedDisplay,
		outputs,
		rotationSupported
	}: {
		display: DisplayDto;
		savedDisplay: DisplayDto;
		outputs: string[];
		rotationSupported: boolean;
	} = $props();

	// wlr-randr transform degrees (counter-clockwise, per Wayland); labels by
	// visible effect, confirmed on-device. Labels resolve inside the template so a
	// language switch updates them without a remount.
	const ROTATIONS = [0, 90, 180, 270];

	function rotationLabel(deg: number): string {
		if (deg === 0) return t('admin.settings.display.rotationLandscape');
		if (deg === 90) return t('admin.settings.display.rotationLeft');
		if (deg === 180) return t('admin.settings.display.rotationUpsideDown');
		if (deg === 270) return t('admin.settings.display.rotationRight');
		return `${deg}°`;
	}
</script>

<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
	<Field
		label={t('admin.settings.display.backend')}
		help={t('admin.settings.display.backendHelp')}
		changed={display.backend !== savedDisplay.backend}
		onrevert={() => (display.backend = savedDisplay.backend)}
	>
		<select class="select" bind:value={display.backend}>
			{#each ['wlopm', 'vcgencmd'] as b (b)}
				<option value={b}>{b}</option>
			{/each}
		</select>
	</Field>
	{#if display.backend === 'wlopm'}
		<Field
			label={t('admin.settings.display.output')}
			help={t('admin.settings.display.outputHelp')}
			class="md:col-span-2"
			changed={display.output !== savedDisplay.output}
			onrevert={() => (display.output = savedDisplay.output)}
		>
			<DeviceCombobox bind:value={display.output} options={outputs} placeholder="HDMI-A-1" />
		</Field>
		<Field
			label={t('admin.settings.display.rotation')}
			help={t('admin.settings.display.rotationHelp')}
			class="md:col-span-2"
			changed={display.rotation !== savedDisplay.rotation}
			onrevert={() => (display.rotation = savedDisplay.rotation)}
		>
			<select
				class="select"
				bind:value={display.rotation}
				disabled={!rotationSupported}
				data-testid="setting-rotation"
			>
				{#each ROTATIONS as r (r)}
					<option value={r}>{rotationLabel(r)}</option>
				{/each}
			</select>
			{#if !rotationSupported}
				<p class="text-surface-500-400 text-xs" data-testid="setting-rotation-hint">
					{t('admin.settings.display.rotationHint')}
				</p>
			{/if}
		</Field>
	{/if}
</div>
