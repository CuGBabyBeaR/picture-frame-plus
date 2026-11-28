<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { t } from '#lib/i18n/index.js';
	import PasswordInput from '#lib/PasswordInput.svelte';

	let {
		value = $bindable(''),
		isSet = $bindable(false),
		wasSet,
		label,
		placeholder,
		warningText,
		clearTestid,
		...rest
	}: Omit<HTMLInputAttributes, 'value' | 'placeholder'> & {
		value?: string;
		isSet: boolean;
		wasSet: boolean;
		label: string;
		placeholder?: string;
		warningText?: string;
		clearTestid?: string;
	} = $props();
</script>

<div>
	<label class="label">
		<span class="label-text">{label}</span>
		<div class="flex w-full gap-2">
			<PasswordInput
				{...rest}
				bind:value
				placeholder={isSet ? '••••••••' : (placeholder ?? t('common.notSet'))}
			/>
			{#if isSet}
				<button
					type="button"
					class="btn btn-sm preset-tonal-error shrink-0"
					data-testid={clearTestid}
					onclick={() => {
						isSet = false;
						value = '';
					}}
				>
					{t('common.clear')}
				</button>
			{/if}
		</div>
	</label>
	{#if wasSet && !isSet}
		<p class="text-warning-600 mt-1 text-xs">{warningText ?? t('common.secretWillBeRemoved')}</p>
	{/if}
</div>
