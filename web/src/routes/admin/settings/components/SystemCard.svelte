<script lang="ts">
	import type { ConfigDto } from '#lib/api/types.gen.js';
	import { t } from '#lib/i18n/index.js';
	import Field from './Field.svelte';

	let {
		logLevel = $bindable(),
		savedLogLevel,
		levels
	}: {
		logLevel: ConfigDto['log_level'];
		savedLogLevel: ConfigDto['log_level'];
		levels: string[];
	} = $props();
</script>

<Field
	label={t('admin.settings.system.logLevel')}
	help={t('admin.settings.system.logLevelHelp')}
	changed={logLevel !== savedLogLevel}
	onrevert={() => (logLevel = savedLogLevel)}
>
	<select class="select" bind:value={logLevel}>
		{#each levels as level (level)}
			<option value={level}>{level}</option>
		{/each}
	</select>
</Field>
