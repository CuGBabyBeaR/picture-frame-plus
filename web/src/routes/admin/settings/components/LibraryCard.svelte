<script lang="ts">
	import type { LibraryDto } from '#lib/api/types.gen.js';
	import { DURATIONS } from '#lib/duration.js';
	import { t } from '#lib/i18n/index.js';
	import SecretField from '#lib/SecretField.svelte';
	import DurationSlider from './DurationSlider.svelte';
	import Field from './Field.svelte';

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
		errors?: { share_url?: string };
	} = $props();
</script>

<div class="space-y-4">
	<Field
		label={t('admin.settings.library.backend')}
		help={t('admin.settings.library.backendHelp')}
		changed={library.backend !== savedLibrary.backend}
		onrevert={() => (library.backend = savedLibrary.backend)}
	>
		<select class="select" bind:value={library.backend} data-testid="library-backend">
			{#each backends ?? ['fs', 'immich'] as b (b)}
				<option value={b}>{b}</option>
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
</div>
