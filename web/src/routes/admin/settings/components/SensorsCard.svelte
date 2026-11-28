<script lang="ts">
	import type { SensorDto, ConfigMetaBody } from '#lib/api/types.gen.js';
	import { PencilIcon, PlusIcon, TrashIcon } from '@lucide/svelte';
	import { t } from '#lib/i18n/index.js';
	import SensorDialog from './SensorDialog.svelte';
	import Field from './Field.svelte';
	import DeviceCombobox from './DeviceCombobox.svelte';

	// Resolved inside the template so a language switch re-renders the badges.
	function typeLabel(type: string): string {
		if (type === 'ble') return t('admin.settings.sensors.typeBle');
		if (type === 'mqtt-subscriber') return t('admin.settings.sensors.typeMqtt');
		if (type === 'mock') return t('admin.settings.sensors.typeMock');
		return type;
	}

	function sensorKinds(s: SensorDto): string[] {
		const kinds: string[] = [];
		const add = (k?: string) => {
			if (k && !kinds.includes(k)) kinds.push(k);
		};
		for (const c of s.characteristics ?? []) add(c.kind);
		for (const r of s.mock_readings ?? []) add(r.kind);
		add(s.kind);
		return kinds;
	}

	let {
		sensors = $bindable(),
		bluetoothAdapter = $bindable(),
		savedBluetoothAdapter,
		adapters,
		meta,
		errors
	}: {
		sensors: SensorDto[] | null;
		bluetoothAdapter: string;
		savedBluetoothAdapter: string;
		adapters: string[];
		meta: ConfigMetaBody;
		errors?: Record<string, string>;
	} = $props();

	// undefined = closed, null = adding new, SensorDto = editing existing
	let dialogSensor = $state<SensorDto | null | undefined>(undefined);

	function handleSensorSave(newSensor: SensorDto, oldSensor?: SensorDto | null) {
		const list = sensors ?? [];
		const idx = oldSensor ? list.findIndex((s) => s.id === oldSensor.id) : -1;
		if (idx >= 0) {
			sensors![idx] = newSensor;
		} else {
			sensors = [...list, newSensor];
		}
		dialogSensor = undefined;
	}

	function removeSensor(id: string) {
		sensors = (sensors ?? []).filter((s) => s.id !== id);
	}
</script>

<div class="space-y-4">
	<Field
		label={t('admin.settings.sensors.bluetoothAdapter')}
		help={t('admin.settings.sensors.bluetoothAdapterHelp')}
		changed={bluetoothAdapter !== savedBluetoothAdapter}
		onrevert={() => (bluetoothAdapter = savedBluetoothAdapter)}
	>
		<DeviceCombobox bind:value={bluetoothAdapter} options={adapters} placeholder="hci0" />
	</Field>
	<div class="border-surface-300-700 space-y-2 border-t pt-4">
		<span class="label-text">{t('admin.settings.sensors.list')}</span>
		{#if (sensors ?? []).length === 0}
			<p class="text-surface-500-400 py-2 text-sm">{t('admin.settings.sensors.empty')}</p>
		{/if}
		{#each sensors ?? [] as sensor (sensor.id)}
			{const sensorError = $derived(errors?.[sensor.id])}
			<div
				data-testid="sensor-row-{sensor.id}"
				class="rounded-lg border px-3 py-2 {sensorError
					? 'border-error-500'
					: 'border-surface-300-700'}"
			>
				<div class="flex items-center justify-between gap-2">
					<div class="min-w-0 space-y-1">
						<div class="flex items-center gap-2">
							<span class="truncate font-medium">{sensor.role || sensor.id}</span>
							<span class="badge preset-tonal-surface text-xs">
								{typeLabel(sensor.type)}
							</span>
						</div>
						<div class="text-surface-500-400 flex flex-wrap items-center gap-1.5 text-xs">
							<span class="font-mono">{sensor.id}</span>
							{#each sensorKinds(sensor) as kind (kind)}
								<span class="badge preset-tonal-primary text-xs">{kind}</span>
							{/each}
						</div>
					</div>
					<div class="flex shrink-0 gap-1">
						<button
							class="btn-icon btn-icon-sm preset-tonal-surface"
							aria-label={t('admin.settings.sensors.edit', { id: sensor.id })}
							data-testid="sensor-edit-{sensor.id}"
							onclick={() => (dialogSensor = sensor)}
						>
							<PencilIcon size={14} />
						</button>
						<button
							class="btn-icon btn-icon-sm preset-tonal-error"
							aria-label={t('admin.settings.sensors.delete', { id: sensor.id })}
							data-testid="sensor-delete-{sensor.id}"
							onclick={() => removeSensor(sensor.id)}
						>
							<TrashIcon size={14} />
						</button>
					</div>
				</div>
				{#if sensorError}
					<p class="text-error-500 mt-1.5 text-xs">{sensorError}</p>
				{/if}
			</div>
		{/each}
		<button
			class="btn preset-tonal-primary w-full"
			data-testid="sensor-add"
			onclick={() => (dialogSensor = null)}
		>
			<PlusIcon size={16} /> {t('admin.settings.sensors.add')}
		</button>
	</div>
</div>

{#if dialogSensor !== undefined}
	<SensorDialog
		sensor={dialogSensor}
		existing={sensors ?? []}
		{meta}
		onSave={handleSensorSave}
		onCancel={() => (dialogSensor = undefined)}
	/>
{/if}
