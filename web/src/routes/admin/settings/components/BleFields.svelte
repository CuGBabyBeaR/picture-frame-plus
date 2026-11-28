<script lang="ts">
	import type { SensorDto, CharacteristicDto, ConfigMetaBody } from '#lib/api/types.gen.js';
	import { PlusIcon, XIcon } from '@lucide/svelte';
	import { DURATIONS } from '#lib/duration.js';
	import { t } from '#lib/i18n/index.js';
	import DurationSlider from './DurationSlider.svelte';

	let {
		draft = $bindable(),
		saved,
		meta
	}: {
		draft: SensorDto;
		saved: SensorDto | null;
		meta: ConfigMetaBody;
	} = $props();

	if (!draft.poll_interval) {
		draft.poll_interval = '';
	}
	if (!draft.reset_after) {
		draft.reset_after = '';
	}

	function addCharacteristic() {
		draft.characteristics = [...(draft.characteristics ?? []), { uuid: '', kind: '', decoder: '' }];
	}

	function removeCharacteristic(i: number) {
		draft.characteristics?.splice(i, 1);
	}

	function updateCharacteristic(i: number, patch: Partial<CharacteristicDto>) {
		const current = draft.characteristics?.[i];
		if (current) draft.characteristics![i] = { ...current, ...patch };
	}
</script>

<div class="grid grid-cols-1 gap-3 md:grid-cols-2">
	<label class="label">
		<span class="label-text">{t('admin.settings.ble.mac')}</span>
		<input class="input" type="text" bind:value={draft.mac} placeholder="AA:BB:CC:DD:EE:FF" />
	</label>
	<label class="label">
		<span class="label-text">{t('admin.settings.ble.addressType')}</span>
		<select class="select" bind:value={draft.address_type}>
			{#each meta.address_types ?? [] as at (at)}
				<option value={at}>{at}</option>
			{/each}
		</select>
	</label>
	<DurationSlider
		label={t('admin.settings.ble.pollInterval')}
		scale={DURATIONS.sensorPoll}
		testid="sensor-poll"
		bind:value={draft.poll_interval}
		saved={saved?.poll_interval}
	/>
	<DurationSlider
		label={t('admin.settings.ble.resetAfter')}
		help={t('admin.settings.ble.resetHelp')}
		scale={DURATIONS.sensorReset}
		testid="sensor-reset"
		zeroLabel={t('common.off')}
		bind:value={draft.reset_after}
		saved={saved?.reset_after}
	/>
</div>

<div class="space-y-2">
	<div class="flex items-center justify-between">
		<span class="label-text font-medium">{t('admin.settings.ble.characteristics')}</span>
		<button type="button" class="btn btn-sm preset-tonal-primary" onclick={addCharacteristic}>
			<PlusIcon size={14} /> {t('common.add')}
		</button>
	</div>
	{#each draft.characteristics ?? [] as char, i (i)}
		<div class="grid grid-cols-[1fr_1fr_1fr_auto] items-end gap-2">
			<label class="label">
				<span class="label-text text-xs">UUID</span>
				<input
					class="input input-sm"
					type="text"
					value={char.uuid}
					oninput={(e) => updateCharacteristic(i, { uuid: e.currentTarget.value })}
				/>
			</label>
			<label class="label">
				<span class="label-text text-xs">{t('admin.settings.ble.kind')}</span>
				<select
					class="select select-sm"
					value={char.kind}
					onchange={(e) => updateCharacteristic(i, { kind: e.currentTarget.value })}
				>
					<option value="">—</option>
					{#each meta.kinds ?? [] as k (k)}
						<option value={k}>{k}</option>
					{/each}
				</select>
			</label>
			<label class="label">
				<span class="label-text text-xs">{t('admin.settings.ble.decoder')}</span>
				<select
					class="select select-sm"
					value={char.decoder}
					onchange={(e) => updateCharacteristic(i, { decoder: e.currentTarget.value })}
				>
					<option value="">—</option>
					{#each meta.decoders ?? [] as d (d)}
						<option value={d}>{d}</option>
					{/each}
				</select>
			</label>
			<button
				type="button"
				class="btn btn-sm preset-tonal-error mb-0.5"
				onclick={() => removeCharacteristic(i)}
			>
				<XIcon size={14} />
			</button>
		</div>
	{/each}
</div>
