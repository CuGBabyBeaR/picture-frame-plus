import type { Locale } from './index.js';

// Intl.PluralRules construction is not free on ARMv6, so keep one instance per
// locale. This lives outside state.svelte.ts on purpose: the cache is a plain
// Map with no reactivity, and a SvelteMap lookup would add overhead to a hot path.
const pluralRules = new Map<Locale, Intl.PluralRules>();

export function rulesFor(locale: Locale): Intl.PluralRules {
	let rules = pluralRules.get(locale);
	if (!rules) {
		rules = new Intl.PluralRules(locale);
		pluralRules.set(locale, rules);
	}
	return rules;
}
