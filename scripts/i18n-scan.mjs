#!/usr/bin/env node
// Reports user-visible English strings that are not yet routed through t()/tp().
// Zero dependency: a heuristic scan, meant as a checklist, not a compiler.
//
//   node scripts/i18n-scan.mjs           # summary per file
//   node scripts/i18n-scan.mjs --details # one line per hit
//
// Heuristics: looks at text nodes and common copy-bearing attributes in .svelte
// files, then drops hits that are clearly code (class=, data-testid=, imports,
// single symbols, CSS values) or already translated (t(...) / {t(...)}).
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';

const ROOT = new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const SRC = join(ROOT, 'web/src');
const details = process.argv.includes('--details');

// Attributes that carry copy (not styling/behaviour).
const COPY_ATTRS = ['label', 'help', 'placeholder', 'title', 'aria-label', 'alt', 'zeroLabel', 'testId'];
// Values that are code identifiers or units, not prose.
const IGNORE_VALUE = /^(|—|-|·|\/|%|°C|°F|px|rem|em|auto|en|zh-CN|fs|immich|wlopm|hci0|info|debug|warn|error|GET|POST|PUT|DELETE)$/;

// Non-prose examples that would otherwise read as prose: URLs, MAC addresses,
// identifier examples, connector names and bare readouts like "{signal}%".
// These stay untranslated by design, so they must not count as residue.
const NOT_COPY_PATTERNS = [
	/^(https?|tcp|mqtt|wss?):\/\//i, // example endpoints
	/^([0-9A-F]{2}:){5}[0-9A-F]{2}$/i, // MAC address example
	/^[a-z_]+(\.[a-z_]+)+$/i, // dotted paths: main.temp
	/^[a-z][a-z0-9_-]*(\/[a-z0-9_-]+)+$/i, // topic paths: sensors/room/temp
	/^\/(?:[\w.-]+\/)*[\w.-]+$/, // absolute paths: /mnt/nas/Photos
	/^[A-Za-z]+-[A-Z0-9-]+$/, // connector/device ids: HDMI-A-1
	/^\{\w+\}%$/ // bare percent readout
];
const NOT_COPY_EXACT = new Set([
	'Promise', // TS generic caught by the ">text<" text-node heuristic
	'picture_frame',
	'PictureFrame',
	'sensor1'
]);

const looksLikeProse = (s) => {
	const text = s.trim();
	if (!text || text.length < 2) return false;
	if (IGNORE_VALUE.test(text)) return false;
	if (NOT_COPY_EXACT.has(text)) return false;
	if (NOT_COPY_PATTERNS.some((re) => re.test(text))) return false;
	if (!/[A-Za-z]{2}/.test(text)) return false;
	// Code-ish: css tokens, paths, camelCase identifiers, urls, template exprs only.
	if (/^[a-z0-9-]+\/[a-z0-9-]+$/i.test(text)) return false;
	if (/^[a-z-]+(\s+[a-z-]+)*$/.test(text) && !/\s/.test(text) && /^[a-z-]+$/.test(text)) return false;
	if (/^[\w$.]+\(.*\)$/.test(text)) return false;
	if (/^\$|^#|^\.|^[A-Z_]{3,}$/.test(text)) return false;
	if (text.includes('${') && !/\s/.test(text.replace(/\$\{[^}]*\}/g, ''))) return false;
	return true;
};

const walk = (dir) =>
	readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
		const p = join(dir, e.name);
		if (e.isDirectory()) return e.name === 'api' ? [] : walk(p); // generated client
		return /\.svelte$/.test(e.name) ? [p] : [];
	});

const hits = new Map();

for (const file of walk(SRC)) {
	const rel = relative(ROOT, file).replace(/\\/g, '/');
	const src = readFileSync(file, 'utf8');
	const lines = src.split('\n');
	const found = [];

	lines.forEach((line, i) => {
		// Already translated or a comment.
		if (/\bt§?\(|t\(|tp\(/.test(line)) return;
		if (/^\s*(\/\/|\*|<!--)/.test(line)) return;
		if (/import\s|from\s+'/.test(line)) return;

		// Text nodes: >Some text<
		for (const m of line.matchAll(/>\s*([^<>{}\n]{2,})\s*</g)) {
			if (looksLikeProse(m[1])) found.push({ line: i + 1, kind: 'text', text: m[1].trim() });
		}
		// Copy-bearing attributes.
		for (const attr of COPY_ATTRS) {
			const re = new RegExp(`\\b${attr}\\s*=\\s*"([^"]{2,})"`, 'g');
			for (const m of line.matchAll(re)) {
				if (attr === 'testId' || attr === 'testid') continue;
				if (looksLikeProse(m[1])) found.push({ line: i + 1, kind: attr, text: m[1].trim() });
			}
		}
	});

	if (found.length) hits.set(rel, found);
}

let total = 0;
for (const [file, list] of [...hits].sort((a, b) => b[1].length - a[1].length)) {
	total += list.length;
	console.log(`${String(list.length).padStart(4)}  ${file}`);
	if (details) for (const h of list) console.log(`        ${h.line}: [${h.kind}] ${h.text}`);
}
console.log(`\n${total} hardcoded string(s) in ${hits.size} file(s)`);
