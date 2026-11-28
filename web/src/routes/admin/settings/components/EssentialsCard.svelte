<script lang="ts">
	import type { SlideshowDto, DisplayDto, SensorDto, Uidto } from '#lib/api/types.gen.js';
	import { SlidersHorizontalIcon } from '@lucide/svelte';
	import { DURATIONS } from '#lib/duration.js';
	import { applyLanguageSetting, clearStoredLocale, setLocale, t } from '#lib/i18n/index.js';
	import { eq, hasMotionSensor } from '../utils';
	import DurationSlider from './DurationSlider.svelte';
	import LocaleCombobox from './LocaleCombobox.svelte';
	import TimezoneCombobox from './TimezoneCombobox.svelte';
	import Field from './Field.svelte';
	import ToggleRow from './ToggleRow.svelte';
	import ScheduleField from './ScheduleField.svelte';

	let {
		slideshow = $bindable(),
		display = $bindable(),
		ui = $bindable(),
		savedSlideshow,
		savedDisplay,
		savedUi,
		languages = ['auto', 'en', 'zh-CN'],
		sensors,
		errors
	}: {
		slideshow: SlideshowDto;
		display: DisplayDto;
		ui: Uidto;
		savedSlideshow: SlideshowDto;
		savedDisplay: DisplayDto;
		savedUi: Uidto;
		languages?: string[];
		sensors: SensorDto[] | null;
		errors: { schedule?: string };
	} = $props();

	const motion = $derived(hasMotionSensor(sensors));
	const randomizeChanged = $derived(slideshow.randomize !== savedSlideshow.randomize);
	const splitChanged = $derived(slideshow.split_screen !== savedSlideshow.split_screen);
	// structural compare so a new label field is covered without touching this
	const labelsChanged = $derived(!eq(display.labels, savedDisplay.labels));
	const languageChanged = $derived(ui.language !== savedUi.language);

	// Language names are always shown in their own language, so they don't follow t().
	function languageName(tag: string): string {
		if (tag === 'auto') return `${t('settings.language.auto')}`;
		if (tag === 'en') return t('language.en');
		if (tag === 'zh-CN') return t('language.zh-CN');
		return tag;
	}

	// Applied immediately for the open page; saving persists it for the kiosk too.
	// Picking "auto" drops the stored choice so it really follows the browser again.
	function previewLanguage(next: string) {
		if (next === 'en' || next === 'zh-CN') {
			setLocale(next);
			return;
		}
		clearStoredLocale();
		applyLanguageSetting('auto');
	}
</script>

<div id="sec-essentials" class="card bg-surface-100-900 scroll-mt-20 space-y-5 p-6">
	<h2 class="h4 flex items-center gap-2">
		<SlidersHorizontalIcon class="text-primary-500 size-5" />
		{t('admin.settings.essentials.title')}
	</h2>

	<DurationSlider
		label={t('admin.settings.essentials.interval')}
		scale={DURATIONS.slideshowInterval}
		testid="slideshow-interval"
		bind:value={slideshow.interval}
		saved={savedSlideshow.interval}
		changed={slideshow.interval !== savedSlideshow.interval}
		onrevert={() => (slideshow.interval = savedSlideshow.interval)}
	/>

	<ToggleRow
		label={t('admin.settings.essentials.shuffle')}
		checked={slideshow.randomize}
		changed={randomizeChanged}
		onchange={(v) => (slideshow.randomize = v)}
		onrevert={() => (slideshow.randomize = savedSlideshow.randomize)}
	/>

	<ToggleRow
		label={t('admin.settings.essentials.splitScreen')}
		checked={slideshow.split_screen}
		changed={splitChanged}
		onchange={(v) => (slideshow.split_screen = v)}
		onrevert={() => (slideshow.split_screen = savedSlideshow.split_screen)}
		testId="split-screen-switch"
	/>

	<DurationSlider
		label={t('admin.settings.essentials.blankAfter')}
		help={t('admin.settings.essentials.blankAfterHelp')}
		scale={DURATIONS.blankAfter}
		testid="blank-after"
		zeroLabel={t('admin.settings.essentials.never')}
		disabled={!motion}
		bind:value={display.blank_after}
		saved={savedDisplay.blank_after}
		changed={display.blank_after !== savedDisplay.blank_after}
		onrevert={() => (display.blank_after = savedDisplay.blank_after)}
	/>
	{#if !motion}
		<p class="text-surface-500-400 -mt-3 text-xs">
			{t('admin.settings.essentials.motionHint')}
		</p>
	{/if}

	<ScheduleField
		bind:schedule={display.schedule}
		saved={savedDisplay.schedule}
		locale={display.locale}
		error={errors.schedule}
	/>

	<Field
		label={t('admin.settings.essentials.interfaceLanguage')}
		help={t('settings.language.help')}
		changed={languageChanged}
		onrevert={() => {
			ui.language = savedUi.language;
			previewLanguage(savedUi.language);
		}}
	>
		<select
			class="select"
			bind:value={ui.language}
			onchange={() => previewLanguage(ui.language)}
			data-testid="setting-ui-language"
		>
			{#each languages as tag (tag)}
				<option value={tag}>{languageName(tag)}</option>
			{/each}
		</select>
	</Field>

	<Field
		label={t('admin.settings.essentials.clockLanguage')}
		help={t('admin.settings.essentials.clockLanguageHelp')}
		changed={display.locale !== savedDisplay.locale}
		onrevert={() => (display.locale = savedDisplay.locale)}
	>
		<LocaleCombobox bind:value={display.locale} />
	</Field>

	<Field
		label={t('admin.settings.essentials.timezone')}
		help={t('admin.settings.essentials.timezoneHelp')}
		changed={display.timezone !== savedDisplay.timezone}
		onrevert={() => (display.timezone = savedDisplay.timezone)}
	>
		<TimezoneCombobox bind:value={display.timezone} />
	</Field>

	<ToggleRow
		label={t('admin.settings.essentials.hideClockDate')}
		checked={display.hide_clock_date}
		changed={display.hide_clock_date !== savedDisplay.hide_clock_date}
		onchange={(v) => (display.hide_clock_date = v)}
		onrevert={() => (display.hide_clock_date = savedDisplay.hide_clock_date)}
		testId="hide-clock-date-switch"
	/>

	<Field
		label={t('admin.settings.essentials.readingLabels')}
		help={t('admin.settings.essentials.readingLabelsHelp')}
		changed={labelsChanged}
		onrevert={() => (display.labels = { ...savedDisplay.labels })}
	>
		<div class="grid grid-cols-3 gap-2">
			<input
				class="input"
				type="text"
				bind:value={display.labels.outside}
				placeholder={t('admin.settings.essentials.labelOutside')}
				aria-label={t('admin.settings.essentials.ariaOutside')}
				data-testid="setting-label-outside"
			/>
			<input
				class="input"
				type="text"
				bind:value={display.labels.inside}
				placeholder={t('admin.settings.essentials.labelInside')}
				aria-label={t('admin.settings.essentials.ariaInside')}
			/>
			<input
				class="input"
				type="text"
				bind:value={display.labels.humidity}
				placeholder={t('admin.settings.essentials.labelHumidity')}
				aria-label={t('admin.settings.essentials.ariaHumidity')}
			/>
		</div>
	</Field>
</div>
