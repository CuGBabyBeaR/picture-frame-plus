<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Undo2Icon } from '@lucide/svelte';
	import { t } from '#lib/i18n/index.js';
	import InfoTip from '#lib/InfoTip.svelte';

	let {
		label,
		help,
		changed = false,
		error,
		links = [],
		onrevert,
		trailing,
		children,
		class: className = ''
	}: {
		label: string;
		help?: string;
		changed?: boolean;
		error?: string;
		/** Optional "where to find this value" links, rendered under the input. */
		links?: { label: string; href: string }[];
		onrevert?: () => void;
		trailing?: Snippet;
		children: Snippet;
		class?: string;
	} = $props();
</script>

<div class="space-y-1 {className}">
	<div class="flex min-h-6 items-center justify-between gap-2">
		<span class="label-text flex items-center gap-1.5">
			{label}
			{#if help}<InfoTip text={help} />{/if}
			{#if changed}
				<span class="bg-primary-500 size-1.5 rounded-full" title={t('common.modified')}></span>
			{/if}
		</span>
		<div class="flex items-center gap-2">
			{#if trailing}{@render trailing()}{/if}
			{#if changed && onrevert}
				<button
					type="button"
					class="text-surface-500 hover:text-primary-500"
					onclick={onrevert}
					aria-label={t('admin.settings.revertAria', { label })}
				>
					<Undo2Icon class="size-3.5" />
				</button>
			{/if}
		</div>
	</div>
	{@render children()}
	{#if error}<p class="text-error-500 text-xs">{error}</p>{/if}
	{#if links.length > 0}
		<p class="text-surface-500-400 flex flex-wrap gap-x-3 text-xs">
			{#each links as link (link.href)}
				<a
					href={link.href}
					target="_blank"
					rel="external noreferrer"
					class="text-primary-500 hover:underline"
				>
					{link.label}
				</a>
			{/each}
		</p>
	{/if}
</div>
