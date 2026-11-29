<script lang="ts">
	import type { LibraryDto } from '#lib/api/types.gen.js';
	import { DURATIONS } from '#lib/duration.js';
	import { t } from '#lib/i18n/index.js';
	import type { MessageKey } from '#lib/i18n/index.js';
	import SecretField from '#lib/SecretField.svelte';
	import DurationSlider from './DurationSlider.svelte';
	import Field from './Field.svelte';
	import ToggleRow from './ToggleRow.svelte';

	let {
		library = $bindable(),
		savedLibrary,
		backends,
		imagesDir = $bindable(),
		savedImagesDir,
		errors
	}: {
		library: LibraryDto;
		savedLibrary: LibraryDto;
		backends: string[] | null;
		imagesDir: string;
		savedImagesDir: string;
		errors?: {
			share_url?: string;
			dir?: string;
			url?: string;
			max_depth?: string;
			downscale_max_edge?: string;
		};
	} = $props();

	const BACKEND_NAME: Record<string, MessageKey> = {
		fs: 'admin.settings.library.backendName.fs',
		immich: 'admin.settings.library.backendName.immich',
		localdir: 'admin.settings.library.backendName.localdir',
		webdav: 'admin.settings.library.backendName.webdav'
	};

	// A backend added by a newer build has no label yet: show its id, not a raw key.
	function backendLabel(name: string): string {
		const key = BACKEND_NAME[name];
		return key ? t(key) : name;
	}
</script>

<div class="space-y-4">
	<Field
		label={t('admin.settings.library.backend')}
		help={t('admin.settings.library.backendHelp')}
		changed={library.backend !== savedLibrary.backend}
		onrevert={() => (library.backend = savedLibrary.backend)}
	>
		<select class="select" bind:value={library.backend} data-testid="library-backend">
			{#each backends ?? ['fs', 'immich', 'localdir', 'webdav'] as b (b)}
				<option value={b}>{backendLabel(b)}</option>
			{/each}
		</select>
	</Field>

	<Field
		label={t('admin.settings.library.imagesDir')}
		help={t('admin.settings.library.imagesDirHelp')}
		changed={imagesDir !== savedImagesDir}
		onrevert={() => (imagesDir = savedImagesDir)}
	>
		<input class="input" type="text" bind:value={imagesDir} placeholder="images" />
	</Field>

	{#if library.backend !== 'fs'}
		<!-- Only remote sources go through the syncer; uploads are bounded by the browser. -->
		<Field
			label={t('admin.settings.library.downscale')}
			help={t('admin.settings.library.downscaleHelp')}
			error={errors?.downscale_max_edge}
			changed={library.downscale_max_edge !== savedLibrary.downscale_max_edge}
			onrevert={() => (library.downscale_max_edge = savedLibrary.downscale_max_edge)}
		>
			<input
				class="input"
				type="number"
				min="0"
				max="8192"
				step="1"
				bind:value={library.downscale_max_edge}
				data-testid="library-downscale"
			/>
		</Field>
	{/if}

	{#if library.backend === 'immich'}
		<div class="border-surface-300-700 space-y-4 border-l-2 pl-4">
			<Field
				label={t('admin.settings.library.shareUrl')}
				help={t('admin.settings.library.shareUrlHelp')}
				error={errors?.share_url}
				changed={library.immich.share_url !== savedLibrary.immich.share_url}
				onrevert={() => (library.immich.share_url = savedLibrary.immich.share_url)}
			>
				<input
					class="input"
					type="url"
					bind:value={library.immich.share_url}
					placeholder="https://immich.example.com/share/…"
					data-testid="library-share-url"
				/>
			</Field>
			<SecretField
				label={t('admin.settings.library.sharePassword')}
				placeholder={t('admin.settings.library.noPassword')}
				bind:value={library.immich.share_password}
				bind:isSet={library.immich.share_password_set}
				wasSet={savedLibrary.immich.share_password_set}
			/>
			<DurationSlider
				label={t('admin.settings.library.syncInterval')}
				scale={DURATIONS.immichSync}
				testid="immich-sync"
				bind:value={library.immich.sync_interval}
				saved={savedLibrary.immich.sync_interval}
				changed={library.immich.sync_interval !== savedLibrary.immich.sync_interval}
				onrevert={() => (library.immich.sync_interval = savedLibrary.immich.sync_interval)}
			/>
		</div>
	{/if}

	{#if library.backend === 'localdir'}
		<div class="border-surface-300-700 space-y-4 border-l-2 pl-4">
			<Field
				label={t('admin.settings.library.localDir')}
				help={t('admin.settings.library.localDirHelp')}
				error={errors?.dir}
				changed={library.localdir.dir !== savedLibrary.localdir.dir}
				onrevert={() => (library.localdir.dir = savedLibrary.localdir.dir)}
			>
				<input
					class="input"
					type="text"
					bind:value={library.localdir.dir}
					placeholder="/mnt/nas/Photos"
					data-testid="library-localdir"
				/>
			</Field>
			<ToggleRow
				label={t('admin.settings.library.recursive')}
				checked={library.localdir.recursive}
				changed={library.localdir.recursive !== savedLibrary.localdir.recursive}
				onchange={(v) => (library.localdir.recursive = v)}
				onrevert={() => (library.localdir.recursive = savedLibrary.localdir.recursive)}
				testId="library-recursive"
			/>
			<Field
				label={t('admin.settings.library.maxDepth')}
				help={t('admin.settings.library.maxDepthHelp')}
				error={errors?.max_depth}
				changed={library.localdir.max_depth !== savedLibrary.localdir.max_depth}
				onrevert={() => (library.localdir.max_depth = savedLibrary.localdir.max_depth)}
			>
				<input
					class="input"
					type="number"
					min="1"
					max="32"
					step="1"
					disabled={!library.localdir.recursive}
					bind:value={library.localdir.max_depth}
					data-testid="library-max-depth"
				/>
			</Field>
		</div>
	{/if}

	{#if library.backend === 'webdav'}
		<div class="border-surface-300-700 space-y-4 border-l-2 pl-4">
			<Field
				label={t('admin.settings.library.webdavUrl')}
				help={t('admin.settings.library.webdavUrlHelp')}
				error={errors?.url}
				changed={library.webdav.url !== savedLibrary.webdav.url}
				onrevert={() => (library.webdav.url = savedLibrary.webdav.url)}
			>
				<input
					class="input"
					type="url"
					bind:value={library.webdav.url}
					placeholder="https://nas.example.com/dav/Photos"
					data-testid="library-webdav-url"
				/>
			</Field>
			<Field
				label={t('admin.settings.library.webdavUsername')}
				changed={library.webdav.username !== savedLibrary.webdav.username}
				onrevert={() => (library.webdav.username = savedLibrary.webdav.username)}
			>
				<input
					class="input"
					type="text"
					autocomplete="username"
					bind:value={library.webdav.username}
					data-testid="library-webdav-username"
				/>
			</Field>
			<SecretField
				label={t('admin.settings.library.webdavPassword')}
				bind:value={library.webdav.password}
				bind:isSet={library.webdav.password_set}
				wasSet={savedLibrary.webdav.password_set}
				clearTestid="library-webdav-password-clear"
			/>
			<Field
				label={t('admin.settings.library.webdavSubdir')}
				help={t('admin.settings.library.webdavSubdirHelp')}
				changed={library.webdav.subdir !== savedLibrary.webdav.subdir}
				onrevert={() => (library.webdav.subdir = savedLibrary.webdav.subdir)}
			>
				<input
					class="input"
					type="text"
					bind:value={library.webdav.subdir}
					placeholder="2024"
					data-testid="library-webdav-subdir"
				/>
			</Field>
		</div>
	{/if}
</div>
