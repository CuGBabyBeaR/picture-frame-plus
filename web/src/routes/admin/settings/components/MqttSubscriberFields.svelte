<script lang="ts">
	import type { SensorDto, ConfigMetaBody } from '#lib/api/types.gen.js';
	import { t } from '#lib/i18n/index.js';
	import Field from './Field.svelte';

	let {
		draft = $bindable(),
		meta
	}: {
		draft: SensorDto;
		meta: ConfigMetaBody;
	} = $props();
</script>

<Field label={t('admin.settings.mqttSensor.topic')} help={t('admin.settings.mqttSensor.topicHelp')}>
	<input class="input" type="text" bind:value={draft.topic} placeholder="sensors/room/temp" />
</Field>
<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
	<Field label={t('admin.settings.mqttSensor.kind')}>
		<select class="select" bind:value={draft.kind}>
			<option value="">—</option>
			{#each meta.kinds ?? [] as k (k)}
				<option value={k}>{k}</option>
			{/each}
		</select>
	</Field>
	<Field label={t('admin.settings.mqttSensor.parser')} help={t('admin.settings.mqttSensor.parserHelp')}>
		<select class="select" bind:value={draft.parser}>
			<option value="">—</option>
			{#each meta.decoders ?? [] as d (d)}
				<option value={d}>{d}</option>
			{/each}
		</select>
	</Field>
</div>
<Field
	label={t('admin.settings.mqttSensor.jsonField')}
	help={t('admin.settings.mqttSensor.jsonFieldHelp')}
>
	<input class="input" type="text" bind:value={draft.json_field} placeholder="main.temp" />
</Field>
