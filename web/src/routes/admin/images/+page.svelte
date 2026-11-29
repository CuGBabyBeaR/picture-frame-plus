<script lang="ts">
	import type { PageProps } from './$types';
	import { SvelteSet } from 'svelte/reactivity';
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { onMount, onDestroy } from 'svelte';
	import { flip } from 'svelte/animate';
	import {
		ImageIcon,
		CheckIcon,
		MonitorPlayIcon,
		Trash2Icon,
		ArrowUpIcon,
		ArrowDownIcon,
		ChevronsUpIcon,
		ChevronsDownIcon
	} from '@lucide/svelte';
	import { dndzone, SHADOW_ITEM_MARKER_PROPERTY_NAME, type DndEvent } from 'svelte-dnd-action';
	import { deleteImage, deleteImages, setImageOrder, uploadImages } from '#lib/images.js';
	import { toaster } from '#lib/toaster.js';
	import { bulkUploadMessage } from './uploadFeedback';
	import { moveUp, moveDown, moveToStart, moveToEnd } from '#lib/reorder.js';
	import { syncLibrary } from '#lib/library.js';
	import { getSSEContext } from '#lib/sse.svelte.js';
	import { t } from '#lib/i18n/index.js';
	import type { MessageKey } from '#lib/i18n/index.js';
	import ConfirmDialog from '#lib/ConfirmDialog.svelte';
	import Cropper from './components/Cropper.svelte';
	import UploadDropzone from './components/UploadDropzone.svelte';
	import UploadProgress from './components/UploadProgress.svelte';
	import RemoteStatus from './components/RemoteStatus.svelte';
	import Lightbox from './components/Lightbox.svelte';

	let { data }: PageProps = $props();
	const sse = getSSEContext();

	let currentFile = $state<File | null>(null);
	let bulk = $state<{ done: number; total: number } | null>(null);
	let bulkAbort: AbortController | null = null;
	let pendingDelete = $state<string | null>(null);
	let deleting = $state(false);
	let brokenImages = new SvelteSet<string>();
	let lightboxName = $state<string | null>(null);
	let selecting = $state(false);
	let selected = new SvelteSet<string>();
	let bulkConfirm = $state(false);
	let syncing = $state(false);

	const isFs = $derived(data.library?.backend === 'fs');
	const shuffleOn = $derived(data.shuffleOn ?? false);
	// On-screen photos to badge (a split slide shows two).
	const onScreen = $derived(new Set(sse.image?.names ?? []));
	const images = $derived(data.images ?? []);

	let arranging = $state(false);

	function handleFiles(files: File[]) {
		if (files.length === 1) {
			currentFile = files[0];
			return;
		}
		startBulkUpload(files);
	}

	async function startBulkUpload(files: File[]) {
		const controller = new AbortController();
		bulkAbort = controller;
		bulk = { done: 0, total: files.length };
		const result = await uploadImages(files, {
			signal: controller.signal,
			onProgress: (done, total) => (bulk = { done, total })
		});
		bulkAbort = null;
		bulk = null;
		const { type, ...message } = bulkUploadMessage(result);
		toaster[type](message);
	}

	function stopBulkUpload() {
		bulkAbort?.abort();
	}

	onDestroy(() => bulkAbort?.abort());

	type DndItem = { id: string; [key: string]: unknown };

	let arrangeItems = $state<DndItem[] | null>(null);
	let savedOrder: string[] = []; // last server-confirmed order; revert target on a failed save
	let changed = false; // a reorder happened this arrange session
	let saveTimer: ReturnType<typeof setTimeout> | undefined;
	let inFlightSave: Promise<unknown> = Promise.resolve(); // so Done's commit lands after a pending save

	const orderedNames = $derived(
		arrangeItems ? arrangeItems.map((i) => i.id) : (data.images ?? []).map((i) => i.name)
	);

	function isShadowItem(item: DndItem): boolean {
		return SHADOW_ITEM_MARKER_PROPERTY_NAME in item && !!item[SHADOW_ITEM_MARKER_PROPERTY_NAME];
	}

	function handleDnd(e: CustomEvent<DndEvent<DndItem>>) {
		arrangeItems = e.detail.items;
		if (e.type === 'finalize') {
			const ids = e.detail.items.filter((i) => !isShadowItem(i)).map((i) => i.id);
			applyOrder(ids);
		}
	}

	function startArranging() {
		arranging = true;
		changed = false;
		arrangeItems = (data.images ?? [])
			.filter((i) => !brokenImages.has(i.name))
			.map((i) => ({ id: i.name }));
		savedOrder = arrangeItems.map((i) => i.id);
	}

	async function stopArranging() {
		arranging = false;
		clearTimeout(saveTimer);
		saveTimer = undefined;
		if (changed && arrangeItems) {
			await inFlightSave; // let a fired debounce land first so commit wins
			// commit:true tells the server to restart the cycle with the new order.
			await setImageOrder(
				arrangeItems.map((i) => i.id),
				true
			);
		}
		arrangeItems = null;
		changed = false;
		await invalidate('/api/images');
	}

	function applyOrder(next: string[]) {
		changed = true;
		arrangeItems = next.map((id) => ({ id }));
		clearTimeout(saveTimer);
		saveTimer = setTimeout(() => {
			inFlightSave = setImageOrder(next).then((ok) => {
				if (ok) savedOrder = next;
				else if (arranging) arrangeItems = savedOrder.map((id) => ({ id }));
			});
		}, 400);
	}

	function move(name: string, fn: (items: readonly string[], index: number) => string[]) {
		if (!arrangeItems) return;
		const current = arrangeItems.map((i) => i.id);
		const index = current.indexOf(name);
		if (index < 0) return;
		const next = fn(current, index);
		if (next.length === current.length && next.every((n, i) => n === current[i])) return;
		applyOrder(next);
	}

	// One table per sentence keeps a new backend a one-line addition here.
	const SUBTITLE: Record<string, MessageKey> = {
		immich: 'admin.images.subtitleImmich',
		localdir: 'admin.images.subtitleLocalDir',
		webdav: 'admin.images.subtitleWebdav'
	};
	const EMPTY_REMOTE: Record<string, MessageKey> = {
		immich: 'admin.images.emptyRemote',
		localdir: 'admin.images.emptyRemoteLocalDir',
		webdav: 'admin.images.emptyRemoteWebdav'
	};

	function subtitle(): string {
		if (data.library === null) return t('admin.images.subtitleManage');
		const key = SUBTITLE[data.library.backend];
		return key ? t(key) : t('admin.images.subtitleFs');
	}

	function openImage(name: string) {
		if (arranging) return;
		if (selecting) {
			toggleSelect(name);
			return;
		}
		lightboxName = name;
	}

	function toggleSelect(name: string) {
		if (selected.has(name)) selected.delete(name);
		else selected.add(name);
	}

	function startSelecting() {
		selecting = true;
		selected.clear();
	}

	function cancelSelecting() {
		selecting = false;
		selected.clear();
	}

	function requestDelete(name: string) {
		lightboxName = null;
		pendingDelete = name;
	}

	async function confirmDelete() {
		if (!pendingDelete) return;
		deleting = true;
		try {
			await deleteImage(pendingDelete);
		} finally {
			deleting = false;
			pendingDelete = null;
		}
	}

	async function confirmBulkDelete() {
		deleting = true;
		try {
			await deleteImages([...selected]);
		} finally {
			deleting = false;
			bulkConfirm = false;
			selected.clear();
			selecting = false;
		}
	}

	async function handleSync() {
		syncing = true;
		try {
			await syncLibrary(data.library?.sync?.last_sync);
		} finally {
			syncing = false;
		}
	}

	// Refresh sync status periodically for every synced backend; pause while the
	// tab is hidden. The fs backend has nothing to sync, so it is skipped.
	onMount(() => {
		const backend = data.library?.backend;
		if (!backend || backend === 'fs') return;
		const id = setInterval(() => {
			if (document.visibilityState !== 'visible') return;
			invalidate('/api/library');
			invalidate('/api/images');
		}, 30_000);
		return () => clearInterval(id);
	});
</script>

{#snippet photoCard(name: string)}
	<div
		data-testid="photo-card-{name}"
		class="group bg-surface-200-800 relative aspect-video overflow-hidden rounded-lg {selected.has(
			name
		)
			? 'ring-primary-500 ring-2'
			: ''} {onScreen.has(name) ? 'ring-success-500 ring-2' : ''}"
	>
		<button
			type="button"
			class="absolute inset-0 size-full cursor-pointer"
			aria-label={selecting
				? t('admin.images.selectPhoto', { name })
				: t('admin.images.previewPhoto', { name })}
			onclick={() => openImage(name)}
		>
			<img
				src="/img/{name}"
				alt={name}
				data-testid="photo-thumb"
				class="size-full object-cover transition-transform group-hover:scale-105"
				loading="lazy"
				decoding="async"
				onerror={() => brokenImages.add(name)}
			/>
		</button>

		{#if onScreen.has(name)}
			<span
				data-testid="photo-onscreen"
				class="preset-filled-success-500 pointer-events-none absolute top-1.5 left-1.5 flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium shadow"
			>
				<MonitorPlayIcon class="size-3" />{t('admin.images.onScreen')}
			</span>
		{/if}

		{#if selecting}
			<span
				class="pointer-events-none absolute top-1.5 right-1.5 grid size-6 place-items-center rounded-full border-2 {selected.has(
					name
				)
					? 'border-primary-500 bg-primary-500 text-white'
					: 'border-white/80 bg-black/30'}"
			>
				{#if selected.has(name)}<CheckIcon class="size-4" />{/if}
			</span>
		{:else if isFs && !arranging}
			<button
				type="button"
				data-testid="photo-delete-{name}"
				class="btn preset-filled-error-500 absolute top-1.5 right-1.5 hidden px-2 py-1 text-xs group-hover:flex"
				onclick={() => requestDelete(name)}
			>
				<Trash2Icon class="size-3.5" />
			</button>
		{/if}

		{#if arranging}
			<div class="absolute inset-x-1 bottom-1 flex justify-center gap-1 rounded bg-black/40 p-1">
				<button
					type="button"
					class="btn-icon btn-icon-sm preset-tonal"
					data-testid="photo-move-start-{name}"
					aria-label={t('admin.images.moveStart', { name })}
					onclick={() => move(name, moveToStart)}
				>
					<ChevronsUpIcon class="size-4" />
				</button>
				<button
					type="button"
					class="btn-icon btn-icon-sm preset-tonal"
					data-testid="photo-move-up-{name}"
					aria-label={t('admin.images.moveUp', { name })}
					onclick={() => move(name, moveUp)}
				>
					<ArrowUpIcon class="size-4" />
				</button>
				<button
					type="button"
					class="btn-icon btn-icon-sm preset-tonal"
					data-testid="photo-move-down-{name}"
					aria-label={t('admin.images.moveDown', { name })}
					onclick={() => move(name, moveDown)}
				>
					<ArrowDownIcon class="size-4" />
				</button>
				<button
					type="button"
					class="btn-icon btn-icon-sm preset-tonal"
					data-testid="photo-move-end-{name}"
					aria-label={t('admin.images.moveEnd', { name })}
					onclick={() => move(name, moveToEnd)}
				>
					<ChevronsDownIcon class="size-4" />
				</button>
			</div>
		{/if}
	</div>
{/snippet}

<div class="mx-auto w-full max-w-5xl space-y-6">
	<header class="space-y-1">
		<h1 class="h2">{t('admin.images.photos')}</h1>
		<p class="text-surface-500-400 text-sm">{subtitle()}</p>
	</header>

	{#if data.library === null}
		<div class="card bg-surface-100-900 reveal space-y-2 p-6">
			<h2 class="h4 text-error-500">{t('admin.images.statusUnavailable')}</h2>
			<p class="text-surface-500-400 text-sm">
				{data.libraryError ?? t('admin.images.libraryUnreachable')}
				{t('admin.images.uploadDisabled')}
			</p>
		</div>
	{:else if isFs}
		{#if currentFile}
			<div class="card bg-surface-100-900 reveal p-4">
				<Cropper
					file={currentFile}
					onUploaded={() => (currentFile = null)}
					onCancel={() => (currentFile = null)}
				/>
			</div>
		{:else if bulk}
			<div class="reveal">
				<UploadProgress done={bulk.done} total={bulk.total} onStop={stopBulkUpload} />
			</div>
		{:else}
			<div class="reveal"><UploadDropzone onFiles={handleFiles} /></div>
		{/if}
	{:else}
		<RemoteStatus
			sync={data.library.sync}
			shareUrl={data.shareUrl}
			{syncing}
			onSync={handleSync}
			backend={data.library.backend}
		/>
	{/if}

	{#if data.images === null}
		<p class="reveal text-error-500 delay-75">
			{t('admin.images.loadFailed', { error: data.imagesError ?? '' })}
		</p>
	{:else if images.length > 0}
		<div class="space-y-4">
			<div class="reveal flex items-center justify-between gap-2 delay-75">
				<div class="flex items-center gap-2">
					<ImageIcon class="text-primary-500 size-5" />
					<h2 class="h4">{t('admin.images.yourPhotos')}</h2>
					<span class="text-surface-500-400 text-sm">({images.length})</span>
				</div>
				{#if isFs}
					{#if arranging}
						<button
							class="btn btn-sm preset-tonal-surface"
							data-testid="photos-arrange-done"
							onclick={stopArranging}
						>
							{t('common.done')}
						</button>
					{:else if selecting}
						<div class="flex items-center gap-2">
							<button
								class="btn btn-sm preset-filled-error-500 flex items-center gap-1.5"
								data-testid="photos-bulk-delete"
								onclick={() => (bulkConfirm = true)}
								disabled={selected.size === 0}
							>
								<Trash2Icon class="size-4" />{t('admin.images.deleteCount', {
									count: selected.size
								})}
							</button>
							<button
								class="btn btn-sm preset-tonal-surface"
								data-testid="photos-select-cancel"
								onclick={cancelSelecting}
							>
								{t('common.cancel')}
							</button>
						</div>
					{:else}
						<div class="flex items-center gap-2">
							<button
								class="btn btn-sm preset-tonal-surface"
								data-testid="photos-arrange"
								onclick={startArranging}
							>
								{t('admin.images.arrange')}
							</button>
							<button
								class="btn btn-sm preset-tonal-surface"
								data-testid="photos-select"
								onclick={startSelecting}
							>
								{t('admin.images.select')}
							</button>
						</div>
					{/if}
				{/if}
			</div>

			{#if arranging && shuffleOn}
				<div class="card preset-tonal-warning p-3 text-sm" data-testid="photos-shuffle-hint">
					{t('admin.images.shuffleHintPrefix')}
					<a class="anchor" href={resolve('admin/settings')}>{t('admin.nav.settings')}</a>
					{t('admin.images.shuffleHintSuffix')}
				</div>
			{/if}

			{#if arranging && arrangeItems}
				<div
					class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4"
					use:dndzone={{ items: arrangeItems, flipDurationMs: 150 }}
					onconsider={handleDnd}
					onfinalize={handleDnd}
				>
					{#each arrangeItems as item (item.id)}
						<div animate:flip={{ duration: 150 }}>
							{#if isShadowItem(item)}
								<div class="bg-surface-200-800 aspect-video rounded-lg opacity-50"></div>
							{:else}
								{@render photoCard(item.id)}
							{/if}
						</div>
					{/each}
				</div>
			{:else}
				<div class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4">
					{#each orderedNames as name (name)}
						{#if !brokenImages.has(name)}
							{@render photoCard(name)}
						{/if}
					{/each}
				</div>
			{/if}
		</div>
	{:else if !isFs}
		<div
			class="card bg-surface-100-900 text-surface-500-400 reveal flex flex-col items-center gap-2 p-10 text-center delay-75"
		>
			<ImageIcon class="size-8" />
			<p class="font-medium">{t('admin.images.empty')}</p>
			<p class="text-sm">
				{t(EMPTY_REMOTE[data.library?.backend ?? 'immich'] ?? 'admin.images.emptyRemote')}
			</p>
		</div>
	{/if}
</div>

<Lightbox
	name={lightboxName}
	canDelete={isFs}
	onClose={() => (lightboxName = null)}
	onDelete={requestDelete}
/>

<ConfirmDialog
	open={pendingDelete !== null}
	title={t('admin.images.deleteTitle')}
	confirmLabel={deleting ? t('admin.images.deleting') : t('common.delete')}
	busy={deleting}
	confirmTestid="photo-delete-confirm"
	onconfirm={confirmDelete}
	onclose={() => (pendingDelete = null)}
>
	{t('admin.images.deleteBodyPrefix')}
	<span class="font-mono">{pendingDelete}</span>{t('admin.images.deleteBodySuffix')}
</ConfirmDialog>

<ConfirmDialog
	open={bulkConfirm}
	title={t('admin.images.deleteManyTitle', { count: selected.size })}
	confirmLabel={deleting
		? t('admin.images.deleting')
		: t('admin.images.deleteCount', { count: selected.size })}
	busy={deleting}
	confirmTestid="photos-bulk-confirm"
	onconfirm={confirmBulkDelete}
	onclose={() => (bulkConfirm = false)}
>
	{t('admin.images.deleteBulkBody')}
</ConfirmDialog>
