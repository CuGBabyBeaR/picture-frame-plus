<div align="center">

# Picture Frame+

A fork of [MateEke/picture-frame](https://github.com/MateEke/picture-frame) for three pieces of work:
**an i18n rewrite with Simplified Chinese**, **pluggable weather providers**, and **generic NAS
album sources**.

Your photos beside the time, the weather, and the real temperature in your rooms. Motion-aware,
private, and plugged into Home Assistant.

[![Documentation](https://img.shields.io/badge/Documentation-4F46E5?style=for-the-badge)](https://pictureframe.ekemate.hu)
&nbsp;
[![Install](https://img.shields.io/badge/Install-334155?style=for-the-badge)](#install)
&nbsp;
[![Fork diff](https://img.shields.io/badge/Fork%20diff-334155?style=for-the-badge)](#what-this-fork-adds)

<br>

<!-- Badges describe the upstream project, not this fork: this fork publishes no releases of its own. -->
[![Upstream CI](https://github.com/MateEke/picture-frame/actions/workflows/ci.yml/badge.svg)](https://github.com/MateEke/picture-frame/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/MateEke/picture-frame)](LICENSE)

</div>

> ### This is a fork
>
> `CuGBabyBeaR/picture-frame-plus` is a fork of
> [MateEke/picture-frame](https://github.com/MateEke/picture-frame) that adds three features on top
> of it. Upstream main is still at `7ac6aa8`; this fork carries three more commits:
>
> 1. **i18n rewrite and Simplified Chinese** — **developed here.** Upstream has no translation layer
>    at all; every string is hard-coded.
> 2. **Pluggable weather providers** — **developed here.** Upstream only talks to OpenWeatherMap.
> 3. **Generic NAS albums and synced-image downscaling** — **developed here.** Upstream can only
>    read local uploads and Immich share links.
>
> None of the three is in upstream main. Details and file-level diffs:
> [What this fork adds](#what-this-fork-adds).
>
> Write-ups per thread: [i18n](docs/src/content/docs/development/i18n.md) ·
> [weather providers](docs/src/content/docs/manual/weather-providers.md) ·
> [NAS albums](docs/src/content/docs/manual/nas-album.md).
>
> **Written with vibe coding.** The goals, design calls, review and on-device testing are mine; most
> of the code, tests and documentation were produced in a human-AI loop with
> **[CodeBuddy](https://www.codebuddy.ai/)**. Treat it as a working personal build rather than a
> curated library — see [How this is built](#how-this-is-built-vibe-coding-with-codebuddy).
>
> **Not a long-term fork.** I do not intend to maintain this indefinitely. If the upstream author
> wants any or all of thread 3, I am glad to open a PR or hand over the commits for cherry-picking;
> see [Maintenance](#maintenance).
>
> **No releases and no working `install.sh` are published here.** `deploy/install.sh` still points at
> the upstream release feed (`REPO="MateEke/picture-frame"`), so running it installs the upstream
> binary, not this fork. Read [Install](#install) before using it.

![The frame showing a photo with the time, date, and indoor and outdoor readings](docs/src/assets/screenshots/kiosk.png)

It runs as a single static binary that serves both the on-screen kiosk display and a browser admin
interface, so you set everything up without re-flashing. It is light enough for a Raspberry Pi Zero
W driving an HD screen, and written in Go and Svelte.

## What this fork adds

All three threads were developed in this fork; upstream main (`7ac6aa8`) contains none of them. The
table is the high-level delta, the sub-sections are the walkthroughs.

| Area | Upstream (`7ac6aa8`) | This fork |
| --- | --- | --- |
| UI language | English strings hard-coded in components | `core`/`admin` dictionaries, `en` + `zh-CN`, `t()`/`tp()` |
| Weather | one OpenWeatherMap adapter | five selectable providers, each with its own location format |
| Album sources | local uploads, Immich share link | **+ `localdir`** (a folder already mounted from the NAS) and **+ `webdav`** |
| Synced image size | stored byte-for-byte as downloaded | rewritten to `downscale_max_edge` (default **1920**) |
| Library admin UI | Immich-only status card | one `RemoteStatus` card, worded per backend (Immich, localdir, WebDAV) |
| Slideshow vs. sync | syncer only calls `Next()` when the library was empty | `Slideshow.Refresh()` rebuilds the plan whenever a sync renames or adds files |
| Pi 1 scheduling | default unit priorities | backend `IOSchedulingClass=idle`, browser `Nice=-5` |
| Windows development | `make build` | `node scripts/build.mjs` (works without GNU make, survives IDE shims) |

### i18n rewrite and Simplified Chinese

Upstream hard-codes English in the components. This fork adds a dependency-free translation kernel
under `web/src/lib/i18n/`:

- dictionaries are object literals split into `core` (shell, kiosk, shared helpers) and `admin`
  (`/admin/**` and `/login`), so roughly 440 admin-only strings never reach the kiosk bundle;
- `en` is the reference language and `zh-CN` ships with it; each translated file ends with
  `satisfies Record<keyof typeof en…, string>`, so a missing key is a type error rather than a blank
  label;
- `t()` for plain strings and `tp()` for plural-aware ones, with per-language plural rules;
- `node scripts/i18n-scan.mjs` flags keys that templates use but the dictionaries do not define;
- the language is picked in the admin UI.

Reference: [`development/i18n.md`](docs/src/content/docs/development/i18n.md).

### Pluggable weather providers

Upstream has a single OpenWeatherMap path. This fork turns weather into a provider registry, chosen
in the admin UI:

| Source | Key | Location given as | Free tier |
| --- | --- | --- | --- |
| `openmeteo` (default) | none | `lat` / `lon` | non-commercial |
| `openweathermap` | key | `lat` / `lon` | 1000 req/day |
| `qweather` | host + key | `lon,lat` | ≈1000 req/day |
| `amap` | web service key | `adcode` | ≈5000 req/month |
| `sojson` | none | `city_code` | none promised |

Providers do not share a payload shape — Amap returns a Chinese condition word rather than an icon
code — so each adapter normalises its own response before the overlay renders it.

Reference: [`manual/weather-providers.md`](docs/src/content/docs/manual/weather-providers.md).

### Remote album backends: `localdir` and `webdav`

Upstream can only read local uploads and Immich share links. This fork adds two more sources:

- **`localdir`** — walk a folder that the OS already mounted (SMB/NFS/CIFS). Nothing is written back
  to the share; the frame copies what it needs into its own library.
- **`webdav`** — pull from any WebDAV collection (NAS share, Nextcloud, …) when the frame cannot
  mount the share itself. Basic auth is sent in clear text, so use an `https` URL and a dedicated
  read-only account.

Both are read-only in the admin UI and reconcile every 15 minutes — a fixed `scanSyncInterval` in
`cmd/picture-frame/wiring.go`, matching the Immich default. Only `[library.immich].sync_interval` is
configurable.

```toml
[library]
backend = "localdir"        # fs | immich | localdir | webdav

[library.localdir]
dir       = "/mnt/nas/Photos"
recursive = true
max_depth = 4

# or
[library.webdav]
url      = "https://nas.example.com/dav/Photos"
username = "frame"
password = ""
```

Full walkthrough: [`docs/src/content/docs/manual/nas-album.md`](docs/src/content/docs/manual/nas-album.md).

### Synced-image downscaling

A synced photo is rewritten to `downscale_max_edge` before it lands in the library. The default
**1920** is the same long edge the browser already applies to uploads (`MAX_EDGE` in
`web/src/lib/imageProcessing.ts`), so the two paths finally share one cap.

What makes it cheap enough for a single-core Pi:

- the box filter runs on the **decoded YCbCr/Gray planes**, not on an RGBA copy — the scaling step
  allocates ~1.8 MB instead of ~53 MB per 12 MP image;
- **EXIF rotation happens after scaling**, so the rotation never allocates a second full-size frame;
- images that already fit, and anything above the **12 MP decode guard**, are stored untouched;
- `downscale_max_edge = 0` keeps originals byte-for-byte, and the `fs`/`immich` paths behave exactly
  as before.

Re-encoding drops EXIF, so a camera-rotated photo comes out upright in pixels rather than metadata.

Full reference: [`docs/src/content/docs/reference/configuration.md`](docs/src/content/docs/reference/configuration.md)
and [`docs/src/content/docs/manual/photos.md`](docs/src/content/docs/manual/photos.md).

### Slideshow and sync stay in step

A sync can rename or delete files underneath an already-planned slide. `Slideshow.Refresh()` lets
the syncer rebuild the plan and republish immediately, and also resumes a slideshow that paused while
the library was momentarily empty — without shortening the dwell of the slide on screen.

### Pi 1 notes

[`docs/src/content/docs/getting-started/pi1-deploy-checklist.md`](docs/src/content/docs/getting-started/pi1-deploy-checklist.md)
covers the oldest supported boards (Pi 1 Model B rev2 at 700 MHz, Zero WH at 1 GHz): power, 32-bit
Lite image, forcing 1280×720, and the things that make a single ARMv6 core survive a photo library.

The two scheduling changes live in `deploy/systemd/` and are applied as drop-ins (see [Install](#install)).

### Development on Windows

`node scripts/build.mjs` wraps the same commands as `make build`, but drops the
`NODE_OPTIONS=--require=...node-language-shim.cjs` token that some IDEs inject. That shim turns
`fs.rmSync` into a trash operation, which makes `adapter-static`, the OpenAPI plugin, and
`svelte-kit sync` fail while clearing their output directories.

## Highlights

- **Smooth crossfades:** fluid fade transitions between photos, even on hardware as modest as a
  Raspberry Pi Zero W driving an HD display.
- **Motion-aware screen power:** the panel blanks when the room is empty and wakes on motion. A
  manual on/off override persists across restarts.
- **Your photos, your way:** local uploads (cropped in the browser), a synced
  [Immich](https://immich.app) album, a folder already mounted from your NAS, or any WebDAV
  collection.
- **Two-way Home Assistant:** publishes sensor and screen state over MQTT with auto-discovery, and
  lets Home Assistant control the frame.
- **Live overlay:** a localized clock and date, weather (OpenWeatherMap), and live Bluetooth or
  MQTT sensor readings, captioned in your own words.
- **Built-in Wi-Fi management:** including a self-hosted access-point fallback with a captive portal
  when no known network is in range.
- **Local-first:** runs entirely on your LAN with no cloud account. The only things that reach the
  internet are the optional weather feed and clock sync. Add an RTC module and it runs fully
  offline, even air-gapped.
- **Highly customizable:** every option is set from the admin interface and saved to a TOML file.

## See it in action

https://github.com/user-attachments/assets/cee342a3-6438-43ce-9a11-cfcd60533817

## Tested hardware

The frame has been run end to end on these two boards — both 512 MB, single-core ARMv6 with no NEON,
driving a 720p panel:

- **Raspberry Pi 1 Model B (rev2, 512 MB)**
- **Raspberry Pi Zero WH**

The system-level steps for both are in
[`getting-started/pi1-deploy-checklist.md`](docs/src/content/docs/getting-started/pi1-deploy-checklist.md).
1080p panels are **not** covered: the extra pixels cost decode and compositing time that a single
700 MHz–1 GHz ARMv6 core does not have.

## Documentation

The upstream documentation lives at **<https://pictureframe.ekemate.hu>** and covers installation, a
guided tour of the admin interface, and every configuration option. For the engineering notes, see
[The story & the hard parts](https://pictureframe.ekemate.hu/development/story/).

Each of the three threads has its own write-up in the repository, whichever side of the fork it
landed on:

- **i18n** — [`development/i18n.md`](docs/src/content/docs/development/i18n.md) covers where the
  strings live, the `core`/`admin` split, `t()` versus plural-aware `tp()`, adding a language, and
  the `scripts/i18n-scan.mjs` check. The user-facing side is the language picker in the admin UI.
- **Weather providers** — [`manual/weather-providers.md`](docs/src/content/docs/manual/weather-providers.md)
  compares the sources (Open-Meteo, QWeather, Amap, sojson, OpenWeatherMap) by key, how each takes its
  location (`adcode` for Amap), resolution, free tier and failure behaviour;
  [`manual/weather.md`](docs/src/content/docs/manual/weather.md) covers placement and units on the
  overlay.
- **NAS albums** — [`manual/nas-album.md`](docs/src/content/docs/manual/nas-album.md) is the
  mounted-folder and WebDAV walkthrough, including the sizing/speed trade-offs; the Pi 1 steps are in
  [`getting-started/pi1-deploy-checklist.md`](docs/src/content/docs/getting-started/pi1-deploy-checklist.md).

Also worth reading: [`manual/photos.md`](docs/src/content/docs/manual/photos.md) (the long-edge
limit and what uploads do differently) and [`reference/configuration.md`](docs/src/content/docs/reference/configuration.md)
(every key, including the new library sections).

## Install

**This fork publishes no release assets.** There are two supported ways in, and neither uses the
fork's own `install.sh` to fetch a binary (it would fetch upstream's).

### A. Add this fork to a frame already running upstream

```sh
# on a build machine with Go, Node and GNU make
make build                      # -> dist/picture-frame (linux/armv6)
scp dist/picture-frame frame:~/picture-frame/picture-frame.new

# on the frame, swap the binary and restart the service
ssh frame 'sudo systemctl stop kiosk-backend && \
           mv ~/picture-frame/picture-frame.new ~/picture-frame/picture-frame && \
           sudo systemctl start kiosk-backend'
```

Adjust the path if you installed with `--install-dir` (the default is `~/<user>/picture-frame`, and
the binary is `picture-frame` inside it).

### B. Fresh frame: upstream installer first, then swap the binary

```sh
curl -fsSL https://github.com/MateEke/picture-frame/releases/latest/download/install.sh | sudo bash
```

That creates the services, the kiosk session and the WiFi fallback with the **upstream** binary.
Afterwards replace `~/picture-frame/picture-frame` with the one built here, as in path A.

### Applying this fork's systemd tuning

The units in `deploy/systemd/` contain two extra lines (backend `IOSchedulingClass=idle`, browser
`Nice=-5`). Do not copy those files over the installed units — they still contain `@@INSTALL_DIR@@`
placeholders. Use drop-ins instead:

```sh
sudo mkdir -p /etc/systemd/system/kiosk-backend.service.d
printf '[Service]\nIOSchedulingClass=idle\n' | sudo tee /etc/systemd/system/kiosk-backend.service.d/io.conf

sudo mkdir -p /etc/systemd/system/kiosk-browser.service.d
printf '[Service]\nNice=-5\n' | sudo tee /etc/systemd/system/kiosk-browser.service.d/nice.conf

sudo systemctl daemon-reload
sudo systemctl restart kiosk-backend kiosk-browser
```

See [`deploy/README.md`](deploy/README.md) for the system-level details behind an install.

## Development

```sh
make build                      # SvelteKit UI + static ARMv6 binary into dist/
node scripts/build.mjs          # same thing without GNU make (Windows-friendly)

node scripts/build.mjs --check  # svelte-kit sync + svelte-check + tsc for e2e
node scripts/build.mjs --host   # backend for this machine: dist/picture-frame.exe
node scripts/build.mjs --ui-only
```

Tests:

```sh
go test ./...
cd web && npm run test:unit -- --run
```

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the development environment and the checks a change
needs to pass.

## How this is built: vibe coding with CodeBuddy

All three threads were developed as **vibe coding**: I set the goals, made the design calls,
reviewed every diff, and tested on the actual frame; the code, tests and documentation were largely
written by **[CodeBuddy](https://www.codebuddy.ai/)** running as an agent over this repository.

What that means if you plan to rely on it:

- the tests are real and are actually run (`go test ./...`, `go vet ./...`,
  `npm run test:unit -- --run`), but none of the three threads has been through a formal review, and
  none of them is upstream yet;
- internal structure follows what the review loop accepted, not a hand-curated public API;
- commit messages describe intent, not a long-term compatibility promise.

The upside is speed — three sizeable features over three days. The trade-off is that this is a
personal build: read the diff before trusting it on hardware you care about.

## Staying in sync with upstream

```sh
git remote add upstream https://github.com/MateEke/picture-frame.git   # once
git fetch upstream
git rebase upstream/main
```

If `github.com` is slow from your network, any GitHub mirror works as the `upstream` URL; keep
`origin` pointed at your own fork.

## Maintenance

**This is not a long-term fork.** I built it for my own frame and I do not plan to track upstream
indefinitely or to keep it building against every future Raspberry Pi OS release.

- **If the upstream author wants a feature:** I am glad to prepare a PR against
  [MateEke/picture-frame](https://github.com/MateEke/picture-frame) for any part of thread 3 — the
  whole NAS album pipeline, only the downscaling code, or just the Pi 1 systemd drop-ins. The work is
  a single self-contained commit (`8ba49b8`), so it can also be cherry-picked directly.
- **Bugs:** open an issue here and I will look at it when I can, with no SLA. Anything that also
  reproduces on upstream is better reported upstream.
- **Want to take over?** Fork this fork; Apache 2.0 already allows it.

None of the three is upstream yet. If the upstream author wants any of them, I am happy to prepare
the PRs — that also puts the fixes where every user gets them.

## License

[Apache 2.0](LICENSE), same as upstream. The original project and all unmodified work is
© the [MateEke/picture-frame](https://github.com/MateEke/picture-frame) authors; this fork's
additions are released under the same license.
