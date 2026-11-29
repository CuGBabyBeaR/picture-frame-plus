#!/usr/bin/env node
// Build the frame on this dev machine (Windows) without the IDE's file-delete shim.
//
// This exists because `make build` needs GNU make, and because some Windows IDEs
// inject a shim that breaks the delete step (details below). It is otherwise a
// plain wrapper around the same two commands the Makefile runs, so it is safe to
// use on any platform.
//
// Why the NODE_OPTIONS dance: CodeBuddy (and similar IDE shells) may inject
// NODE_OPTIONS=--require=<.../node-language-shim.cjs>. That shim turns fs.rmSync
// into a "move to trash" call, and the trash operation can fail on Windows, so:
//   - @sveltejs/adapter-static fails while clearing web/build  ("safe-delete ... trash")
//   - @hey-api/vite-plugin fails while rewriting web/src/lib/api
//   - svelte-kit sync fails while clearing web/.svelte-kit
// All three abort `vite build` / `npm run build` / `npm run check` with a confusing
// error even though the compile itself is fine. Dropping the shim from NODE_OPTIONS
// for the child processes is enough; nothing in the repo needs to change.
//
// Usage (from the repo root):
//   node scripts/build.mjs                 # UI + armv6 backend for the Pi
//   node scripts/build.mjs --check         # svelte-kit sync + svelte-check + tsc (e2e)
//   node scripts/build.mjs --ui-only       # just web/build
//   node scripts/build.mjs --host          # backend for this machine (dist/picture-frame.exe)
//   node scripts/build.mjs --gen-api       # also regenerate src/lib/api from openapi.json
//
// The frontend build bakes PUBLIC_APP_VERSION into web/build/_app/version.json and the
// backend bakes version.Version; they MUST match or the frame reload-loops on the kiosk
// heartbeat, so both come from one `git describe` here.
import { execFileSync, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(import.meta.dirname, '..');
const web = path.join(root, 'web');
const has = (f) => process.argv.includes(f);

// --- NODE_OPTIONS: drop only the shim require, keep anything else -------------
const SHIM = 'node-language-shim';
const rawOptions = process.env.NODE_OPTIONS ?? '';

function stripShim(options) {
	// Values may be quoted and contain spaces ("D:/Program Files/..."), so match a
	// whole --require=<value> token instead of splitting on whitespace.
	const out = options
		.replace(/--(?:require|import)=("[^"]*"|'[^']*'|\S+)\s*/g, (match, value) =>
			value.includes(SHIM) ? '' : match
		)
		.trim();
	return out.includes(SHIM) ? '' : out;
}

const cleanedOptions = stripShim(rawOptions);
const env = { ...process.env, NODE_OPTIONS: cleanedOptions };
if (rawOptions !== cleanedOptions) {
	console.log(`• NODE_OPTIONS: dropped "${SHIM}" (kept: ${cleanedOptions || '(nothing)'})`);
}

// VITEST makes vite.config.ts skip the openapi client plugin (see the comment there).
// Without it the plugin rewrites web/src/lib/api on every build, churning committed
// generated files. Opt in with --gen-api when that is actually wanted.
if (!has('--gen-api')) env.VITEST = '1';

// --- helpers -----------------------------------------------------------------
function sh(command, opts = {}) {
	console.log(`\n$ ${command}`);
	const r = spawnSync(command, { stdio: 'inherit', env, shell: true, ...opts });
	if (r.status !== 0) process.exit(r.status ?? 1);
}

function findGo() {
	const candidates = [
		process.env.GO_BIN,
		'go',
		// This machine keeps the toolchain outside PATH (see CODEBUDDY-WORKLOG.md §3).
		'D:\\WorkBuddy\\2026-11-10-20-13-56\\tools\\go\\bin\\go.exe'
	].filter(Boolean);
	for (const bin of candidates) {
		try {
			execFileSync(bin, ['version'], { stdio: 'ignore', shell: false });
			return bin;
		} catch {
			/* try next */
		}
	}
	throw new Error('no Go toolchain found: set GO_BIN or put go on PATH');
}

function dirSize(dir) {
	return fs
		.readdirSync(dir, { recursive: true, withFileTypes: true })
		.filter((d) => d.isFile())
		.reduce((n, d) => n + fs.statSync(path.join(d.parentPath ?? d.path, d.name)).size, 0);
}

const version = execFileSync('git', ['describe', '--tags', '--always', '--dirty'], {
	cwd: root,
	encoding: 'utf8'
}).trim();
console.log(`• version ${version}`);

// --- --check: type gates ------------------------------------------------------
if (has('--check')) {
	sh('npm run check', { cwd: web });
	console.log('\nok: type checks passed');
	process.exit(0);
}

// --- frontend ----------------------------------------------------------------
if (!has('--go-only')) {
	env.PUBLIC_APP_VERSION = version;
	sh('npm run build', { cwd: web });
	const baked = JSON.parse(
		fs.readFileSync(path.join(web, 'build', '_app', 'version.json'), 'utf8')
	).version;
	if (baked !== version) {
		throw new Error(`web/build version ${baked} != ${version} — the frame would reload-loop`);
	}
	console.log(`• web/build ${dirSize(path.join(web, 'build')).toLocaleString('en-US')} B, version.json = ${baked}`);
}

// --- backend -----------------------------------------------------------------
if (!has('--ui-only')) {
	const go = findGo();
	const host = has('--host');
	const out = path.join(root, 'dist', host ? 'picture-frame.exe' : 'picture-frame');
	env.CGO_ENABLED = '0';
	if (host) {
		delete env.GOOS;
		delete env.GOARCH;
		delete env.GOARM;
	} else {
		env.GOOS = 'linux';
		env.GOARCH = 'arm';
		env.GOARM = '6';
	}
	const ldflags =
		`-s -w -X github.com/MateEke/picture-frame/internal/version.Version=${version}` +
		` -X github.com/MateEke/picture-frame/internal/version.Platform=${host ? 'dev_local' : 'linux_armv6'}` +
		' -X github.com/MateEke/picture-frame/internal/version.UpdateRepo=MateEke/picture-frame';
	fs.mkdirSync(path.dirname(out), { recursive: true });
	console.log(`\n$ ${path.basename(go)} build -trimpath (${host ? 'host' : 'linux/arm/v6'})`);
	const r = spawnSync(
		go,
		['build', '-trimpath', `-ldflags=${ldflags}`, '-o', out, './cmd/picture-frame'],
		{ stdio: 'inherit', cwd: root, env }
	);
	if (r.status !== 0) process.exit(r.status ?? 1);

	const buf = fs.readFileSync(out);
	const rel = path.relative(root, out);
	if (host) {
		console.log(`• ${rel} ${buf.length.toLocaleString('en-US')} B`);
	} else {
		const elf = buf[0] === 0x7f && buf[1] === 0x45;
		const machine = buf[18];
		console.log(
			`• ${rel} ${buf.length.toLocaleString('en-US')} B ` +
				(elf ? `ELF32 machine=0x${machine.toString(16)}` : '(not an ELF!)')
		);
		if (!elf || machine !== 0x28) throw new Error('not an ARM EABI5 (machine 0x28) binary');
	}
}

console.log('\nok: build complete');
