---
title: Pi 1 deployment checklist
description: Take a Raspberry Pi 1 Model B rev2 or a Pi Zero WH to a stable 720p frame, step by step.
---

This is the checklist for the oldest boards the software still runs on: **Pi 1 Model B rev2** and
**Pi Zero WH**, both 512MB / single-core ARMv6 with no NEON. Everything here is a system-level
change on the Pi, done once per device, in order. It assumes the frame's own documentation for
[install](/getting-started/install/) and [configuration](/getting-started/configuration/); it only
adds what those boards need.

::::note[What is promised, and what is not]
720p is the delivery target, and the numbers below are what "working" means on these boards. 1080p
is not covered: the extra pixels cost decode and compositing time that a 700–900MHz core does not
have. If your panel is 1080p, read step 3 before you expect the numbers to hold.
::::

## 1. Before you flash

- [ ] A microSD card of 8GB or more, class A1/A2. The card is the slowest part of every boot, and
      a tired card is the usual cause of "it hangs after a few weeks".
- [ ] A power supply that really delivers 5V 2.5A through a short cable. Undervoltage on a Zero WH
      shows up as Wi-Fi drops and random restarts, never as a warning.
- [ ] A heatsink on the SoC if you intend to overclock. These boards throttle silently.
- [ ] A panel whose **preferred (EDID) mode is 1280×720** if you want the published performance.
      A 1080p panel works, but see the note in step 3.

## 2. Flash a 32-bit Lite image

- [ ] Use a **32-bit (`armhf`) Raspberry Pi OS Lite** image — these two boards are ARMv6 and cannot
      run a 64-bit userland. Take the newest release whose notes still list Pi 1 / Pi Zero (v1)
      support; if a release has dropped ARMv6, stay on the previous one rather than moving forward.
- [ ] Do **not** use the desktop image. It ships a display manager that fights the frame's own
      compositor for the screen.
- [ ] In the imager's advanced options, set the hostname, enable SSH, and set the Wi-Fi country if
      you will use Wi-Fi. A Zero WH has no Ethernet, so Wi-Fi must work before the frame can be
      reached at all.
- [ ] Boot once and confirm the basics:

  ```sh
  uname -m            # armv6l
  cat /etc/os-release # the release you chose
  free -m             # ~430MB usable of 512MB
  ```

  `uname -m` must say `armv6l`. On a `armv7l` or `aarch64` kernel you have the wrong image.

## 3. Make the frame render at 1280×720

The frame's overlay is laid out for 720p, and every pixel above that is paid for twice (decode,
then composite) on a single core. Do this before the first install run, because the installer pins
the HDMI connector itself and will not touch a `video=` entry that already exists.

- [ ] Add a mode to the kernel command line. On current images that file is
      `/boot/firmware/cmdline.txt`; it is one single line, so append rather than inserting a
      newline:

  ```
  video=HDMI-A-1:1280x720@60e
  ```

  `HDMI-A-1` is the usual connector on these boards; check `/sys/class/drm/` if the panel stays
  dark. `e` forces the output enabled, which matters because the screen-power feature turns the
  panel off and on.

- [ ] Reboot, then confirm the output mode:

  ```sh
  wlr-randr          # wlopm backend, after the install below
  ```

  The current mode should read `1280x720`. Without a compositor installed yet, check
  `/sys/class/drm/card*-HDMI-A-*/modes` instead: the first line is what the panel prefers.

:::caution
The kiosk browser sizes itself to the panel's **preferred** EDID mode, not to the mode you force.
On a 1080p panel that means a 1920×1080 surface scaled down by the compositor: it looks right but
costs memory and GPU time, and the numbers in step 8 will not match. Prefer a 720p panel, or
accept the difference knowingly.
:::

## 4. Remove what you do not need

Fewer processes means more of 512MB for the browser. Nothing here is required by the frame.

- [ ] Cap the journal so logs do not fill the card:

  ```sh
  sudo sed -i 's/^#\?SystemMaxUse=.*/SystemMaxUse=32M/' /etc/systemd/journald.conf
  sudo systemctl restart systemd-journald
  ```

- [ ] Keep swap, but bound it. The first sync of a large album is the one moment 512MB is tight;
      a 512MB swap file covers it without thrashing:

  ```sh
  sudo sed -i 's/^CONF_SWAPSIZE=.*/CONF_SWAPSIZE=512/' /etc/dphys-swapfile
  sudo systemctl restart dphys-swapfile
  free -m
  ```

  If you would rather spare the card, install `zram-tools` and set `ALGO=zstd`, `PERCENT=50` in
  `/etc/default/zramswap`. Do not run both — one swap device is enough.

- [ ] Disable services you do not use (leave Bluetooth alone if you have, or plan to add, BLE
      sensors):

  ```sh
  sudo systemctl disable --now cups.service cups-browsed.service ModemManager.service
  ```

- [ ] In `/boot/firmware/config.txt`, switch the analogue audio off and cut the boot delays — the
      card is 512MB and every reserved block counts:

  ```
  dtparam=audio=off
  disable_overscan=1
  disable_splash=1
  boot_delay=0
  ```

## 5. Overclock the Pi 1B, leave the Zero alone

- [ ] Pi 1 Model B rev2 only — add to `/boot/firmware/config.txt`:

  ```
  arm_freq=900
  over_voltage=2
  ```

  A Zero WH already runs at 1GHz and gains nothing from more. Neither board gets NEON or a second
  core from overclocking; this buys back roughly the 200MHz the model B gives up.

- [ ] Reboot, then verify it actually took and is stable:

  ```sh
  vcgencmd measure_clock arm     # frequency(48)=900000000
  vcgencmd measure_temp          # below ~80'C
  vcgencmd get_throttled         # 0x0
  ```

  Anything other than `0x0` from `get_throttled` means undervoltage or thermal throttling has
  already happened since boot: fix the power supply or the cooling, or drop `arm_freq` back to
  `800` and raise `over_voltage` one step at a time while it stays `0x0` and stable.

## 6. Install the frame

- [ ] Run the installer with the compositor backend (the default) and a password, and reboot
      afterwards:

  ```sh
  curl -fsSL https://github.com/MateEke/picture-frame/releases/latest/download/install.sh \
    | sudo bash -s -- --yes --app-password 'choose-something'
  sudo reboot
  ```

- [ ] After the reboot, check that all four units are up and none is restart-looping:

  ```sh
  systemctl is-active seatd labwc kiosk-backend kiosk-browser
  systemctl show kiosk-backend -p NRestarts -p User
  curl -s -o /dev/null -w '%{http_code}\n' http://localhost/healthz   # 204
  ```

  Four `active` lines, a low restart count, and `204`. A restart counter that keeps climbing means
  the browser cannot reach the backend or the compositor — read
  `journalctl -u kiosk-browser -n 50` before changing anything.

- [ ] Note which user the service runs as (`User=` from the line above): it is the account that
      must be able to read a mounted NAS folder later.

::::note
If RAM is the binding constraint and you accept the trade, `--display-backend vcgencmd` drops the
compositor entirely. It is lighter, but it showed instability in testing that the default path does
not, so change one thing at a time and re-run step 8 afterwards.
::::

## 7. Configure for these boards

Open the admin page and set these under **Settings**. Values not mentioned can stay at their
defaults.

- [ ] **Interface language** — your language, or **Match browser**. Independent of **Clock
      language**, which only formats the date and time on the frame.
- [ ] **Weather** — **Data source** `openmeteo` needs no key: set **Latitude** / **Longitude** and
      save. Keep the poll interval at the default 10 minutes or longer; a failed poll backs off on
      its own. See [Weather data sources](/manual/weather-providers/) for the keyed sources.
- [ ] **Photo library** — **Local uploads** if the frame keeps its own photos, or a
      [NAS album](/manual/nas-album/) if they live on a share. Lower **Long edge limit for synced
      images** to 1280 on this hardware: the 1920 default matches browser uploads elsewhere, and
      1280 is what keeps a 12MP original from being decoded here.
- [ ] **Slideshow interval** — 30 seconds or more per photo. The minute tick that redraws the clock
      and weather is the most expensive thing the kiosk does; a fast advance stacks work.
- [ ] **Blank after** — if you have no motion sensor, set it to `0s` so the screen stays on instead
      of blanking on an idle timer you cannot cancel.

Then save, restart when the banner asks, and let the frame settle for a few minutes before
measuring anything.

## 8. Measure it on the machine

Record each number once, right after a fresh boot with photos already synced. These are the values
that decide whether the device is usable, and they are the only way to see a regression later.

- [ ] kiosk memory. The browser is `cog` plus its `WebKitWebProcess`:

  ```sh
  ps -eo rss,comm --sort=-rss | head -8
  ```

  Read `cog` and `WebKitWebProcess` in KB. Write the pair down; the frame is expected to sit well
  under the board's 512MB, and this is the figure a future change gets compared against.

- [ ] backend memory, which should stay in the tens of megabytes:

  ```sh
  ps -o rss=,comm= -C picture-frame
  ```

- [ ] idle CPU. Nothing should be running between slides:

  ```sh
  vmstat 1 5
  ```

  `us` and `sy` should sit near zero with no `si`/`so` (swap traffic). If `si`/`so` are non-zero
  while idle, something is scanning or swapping continuously — check
  `journalctl -u kiosk-backend -n 100`.

- [ ] the minute tick. Sample across a minute boundary:

  ```sh
  top -b -n 2 -d 30 | tail -12
  ```

  The second block is 30 seconds after the first. A single core at 100% for a moment at each minute
  boundary is normal, as long as it drops back afterwards. Sustained load, or a frame that freezes
  while the clock updates, is not — that is the symptom to chase with a slower slideshow interval
  and a 720p output.

- [ ] photo sync on this hardware. With a NAS album of 100 photos of about 12MP, a first sync takes
      minutes, not seconds: images are fetched and scaled one at a time, on purpose. While it runs,
      the slideshow must keep advancing and the health check from step 6 must keep answering `204`.

- [ ] nothing throttled after all of the above:

  ```sh
  vcgencmd get_throttled   # still 0x0
  ```

## 9. If something is wrong

| Symptom                                    | First thing to check                                                                                                                                                                                                        |
| ------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Screen stays black after install           | `systemctl status labwc kiosk-browser`. If `labwc` is up but the panel is dark, the KMS overlay or CMA size is the suspect: add `dtoverlay=vc4-kms-v3d,cma-128` to `config.txt` in place of the plain overlay line, reboot. |
| The overlay is cut off or photos look soft | `wlr-randr` — the output is not 1280×720. Revisit step 3.                                                                                                                                                                   |
| Page loads but never updates               | The kiosk holds an event stream open; a proxy or a browser crash breaks it. `journalctl -u kiosk-browser -n 50`, then `systemctl restart kiosk-browser`.                                                                    |
| `kiosk-backend` restarts in a loop         | `journalctl -u kiosk-backend -n 100`. After 5 failures in 30 minutes systemd gives up on purpose; a failed boot with the NAS missing is the usual cause — check the mount, then `systemctl restart kiosk-backend`.          |
| Everything is slow, swap is active         | `free -m` and `vmstat 1 5`. Too many photos at full size, or a 1080p output, or a slideshow interval that is too short.                                                                                                     |
| Clock drifts, or events arrive late        | The entire device is at capacity. Raise the slideshow interval, confirm 720p output, and check `vcgencmd get_throttled`.                                                                                                    |
| Random reboots or Wi-Fi drops              | Power supply, not software. `vcgencmd get_throttled` will show the undervoltage bit.                                                                                                                                        |

## 10. Keep it that way

- [ ] Re-run step 8 after any OS update, overclock change or backend switch, and compare against
      the numbers you wrote down.
- [ ] Apply frame updates from the admin page rather than by hand: a failed update rolls back to
      the previous release on its own, and a hand-installed binary does not.
- [ ] Back up `config.toml` and the images directory before a re-flash. Neither is inside the
      uploaded release, so a new card starts empty.

For the folder-mounting side of a NAS album, see [NAS albums](/manual/nas-album/); for the
reference of every key used above, see the
[configuration reference](/reference/configuration/).
