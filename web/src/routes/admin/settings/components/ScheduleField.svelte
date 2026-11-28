<script lang="ts">
	import type { ScheduleDto } from '#lib/api/types.gen.js';
	import { XIcon } from '@lucide/svelte';
	import { scheduleSummary } from '#lib/schedule.js';
	import { t } from '#lib/i18n/index.js';
	import { eq } from '../utils';
	import Field from './Field.svelte';

	let {
		schedule = $bindable(),
		saved,
		locale,
		error
	}: {
		schedule: ScheduleDto;
		saved: ScheduleDto;
		locale: string;
		error?: string;
	} = $props();

	// Labels resolve in the template so a language switch relabels the inputs.
	const slots: { key: 'off_at' | 'on_at'; id: string }[] = [
		{ key: 'off_at', id: 'off' },
		{ key: 'on_at', id: 'on' }
	];

	function slotLabel(key: 'off_at' | 'on_at'): string {
		return key === 'off_at'
			? t('admin.settings.schedule.offAt')
			: t('admin.settings.schedule.onAt');
	}
</script>

<Field
	label={t('admin.settings.schedule.title')}
	help={t('admin.settings.schedule.help')}
	changed={!eq(schedule, saved)}
	onrevert={() => (schedule = { ...saved })}
	{error}
>
	<div class="grid grid-cols-2 gap-2">
		{#each slots as slot (slot.id)}
			<label class="space-y-1">
				<span class="text-surface-600-400 text-xs">{slotLabel(slot.key)}</span>
				<div class="relative">
					<input
						class={['input', schedule[slot.key] && 'pe-10']}
						type="time"
						bind:value={schedule[slot.key]}
						aria-invalid={error ? true : undefined}
						data-testid="schedule-{slot.id}"
					/>
					{#if schedule[slot.key]}
						<button
							type="button"
							class="btn-icon btn-icon-xs preset-tonal hover:preset-filled-error-500 absolute end-1.5 top-1/2 -translate-y-1/2"
							aria-label={t('admin.settings.schedule.clear', { id: slot.id })}
							onclick={() => (schedule[slot.key] = '')}
							data-testid="schedule-{slot.id}-clear"
						>
							<XIcon size={16} />
						</button>
					{/if}
				</div>
			</label>
		{/each}
	</div>
	{#if !error}
		<p class="text-surface-500-400 text-xs" data-testid="schedule-summary">
			{scheduleSummary(schedule.off_at, schedule.on_at, locale)}
		</p>
	{/if}
</Field>
