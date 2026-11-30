---
title: NAS albums
description: Show photos that live on a NAS, either from a share mounted on the frame or over WebDAV.
---

The frame can take its photos from a NAS instead of uploading them by hand. There are two routes,
and which one you pick depends on what your NAS offers, not on the frame:

|                        | Mounted folder                           | WebDAV                                   |
| ---------------------- | ---------------------------------------- | ---------------------------------------- |
| Backend                | `localdir`                               | `webdav`                                 |
| The NAS must offer     | an SMB/CIFS or NFS share                 | any WebDAV server                        |
| Where photos are read  | a local path, e.g. `/mnt/nas/Photos`     | an `http(s)://` collection URL           |
| Traffic per sync       | a directory listing                      | a listing plus every new or changed file |
| Extra packages         | `cifs-utils` or `nfs-common`             | none                                     |
| Where credentials live | the OS (`fstab` plus a credentials file) | the frame's own config (write-only)      |

Both routes are read-only: the frame copies each photo into its own images directory, scaled for
the screen, and never writes anything back to the NAS. The Images page therefore loses upload,
crop, delete and arrange, and shows a status card instead. The frame picks its own stable order for
a synced album, so there is nothing to arrange; turn on **Shuffle photos** if you would rather it
varied.

If your NAS can do both, mount the share: a listing is far cheaper than downloading every file,
which matters on a single-core Pi.

## Route 1: mount the share

This works with any NAS that speaks SMB/CIFS or NFS — it is not tied to a brand. The frame only
reads the mounted folder, so all the authentication work happens in the OS.

### Mount an SMB/CIFS share

- [ ] Install the CIFS client on the frame:

  ```sh
  sudo apt install cifs-utils
  ```

- [ ] Create an empty mount point:

  ```sh
  sudo mkdir -p /mnt/nas/Photos
  ```

- [ ] Put the share credentials in a file only root can read. Replace the values with your NAS
      account; `domain` may be left out unless your NAS needs it:

  ```sh
  sudo tee /etc/picture-frame-nas.credentials >/dev/null <<'EOF'
  username=frame
  password=your-nas-password
  domain=WORKGROUP
  EOF
  sudo chown root:root /etc/picture-frame-nas.credentials
  sudo chmod 600 /etc/picture-frame-nas.credentials
  ```

- [ ] Work out which user the frame's service runs as — this user must be able to read the photos:

  ```sh
  systemctl show kiosk-backend -p User
  ```

  The installer runs the service as whoever ran it (usually your login user, `pi` on older
  images). Use that name as `uid`/`gid` below, so the photos are readable without root.

- [ ] Add one line to `/etc/fstab`, replacing `nas.local`, `photos` and the user name. Keep the
      options exactly as shown: `ro` makes the share read-only, `nofail` lets the frame boot with
      the NAS switched off, and the `x-systemd.automount` pair mounts on first access and drops
      the mount again after ten idle minutes.

  ```
  //nas.local/photos /mnt/nas/Photos cifs credentials=/etc/picture-frame-nas.credentials,uid=pi,gid=pi,ro,nofail,_netdev,x-systemd.automount,x-systemd.idle-timeout=10min 0 0
  ```

- [ ] Test the mount before touching the frame's settings:

  ```sh
  sudo systemctl daemon-reload
  sudo mount -a
  ls /mnt/nas/Photos
  sudo -u pi ls /mnt/nas/Photos | head
  ```

  The second listing is the one that matters: it runs as the frame's user. A `Permission denied`
  there means the `uid`/`gid` in `fstab` do not match, not that the frame is misconfigured.

### Mount an NFS export

- [ ] Install the NFS client and create the mount point:

  ```sh
  sudo apt install nfs-common
  sudo mkdir -p /mnt/nas/Photos
  ```

- [ ] Add the export to `/etc/fstab` (`ro`, `nofail` and the automount options matter for the same
      reasons as above):

  ```
  nas.local:/volume1/photos /mnt/nas/Photos nfs defaults,ro,nofail,_netdev,x-systemd.automount,x-systemd.idle-timeout=10min 0 0
  ```

- [ ] Mount it and check the frame's user can read it:

  ```sh
  sudo systemctl daemon-reload
  sudo mount -a
  sudo -u pi ls /mnt/nas/Photos | head
  ```

  NFSv4 decides access by numeric UID, so the export has to grant read to the frame's UID even
  though the share is mounted read-only.

### Point the frame at the folder

- [ ] Open **Settings → Photo library**, set **Backend** to **Mounted folder (NAS)**, and fill in:

  | Field              | Value                                                |
  | ------------------ | ---------------------------------------------------- |
  | Folder to scan     | the mount point, e.g. `/mnt/nas/Photos`              |
  | Include subfolders | on, unless all photos sit directly in that folder    |
  | Subfolder depth    | how many levels below the folder to walk (default 4) |
  | Long edge limit    | leave at `1920` unless you want full-size copies     |

- [ ] Save, then restart when the banner asks. The backend is read at startup, so a change of
      backend or folder takes effect after the restart, not before.

- [ ] Open **Images**. The first sync starts immediately; the status card shows how many photos
      were taken and when it last ran.

## Route 2: WebDAV

Use this when the NAS offers WebDAV but the frame cannot mount its share — a NAS on another
network, a Nextcloud instance, or a share your router will not pass through CIFS.

- [ ] In the NAS, enable WebDAV for one folder and note its URL. The account only needs read
      access to that folder.

- [ ] Open **Settings → Photo library**, set **Backend** to **WebDAV server**, and fill in:

  | Field          | Value                                                                      |
  | -------------- | -------------------------------------------------------------------------- |
  | Collection URL | `https://nas.example.com/dav/Photos` — the folder that holds the photos    |
  | Username       | the WebDAV account                                                         |
  | Password       | its password (stored write-only, never shown again)                        |
  | Subfolder      | optional folder below the URL, e.g. `2024`; leave blank for the URL itself |

- [ ] Save and restart. Use an `https://` URL: WebDAV basic authentication sends the password in
      clear text, so plain `http://` exposes it to anyone on the network path.

- [ ] Open **Images** and check the status card. A rejected login is reported there, with the
      HTTP status and no password in the message.

::::caution
A self-signed certificate is refused, because the frame's HTTP client checks certificates against
the system trust store. Either give the NAS a certificate the Pi trusts, or mount the share
instead.
::::

## What a sync does

Both routes keep a local copy and reconcile it against the source, so the frame never depends on
the NAS being up while it plays:

- The source is listed every 15 minutes. **Sync now** on the Images page runs a pass immediately.
- Only `.jpg` and `.jpeg` are imported, in any capitalisation. PNG, HEIC and RAW are skipped —
  convert them first. Files are stored as JPEG, so accepting a PNG would leave a mislabelled file.
- A photo's identity is its path inside the folder, so editing a file in place updates it, while
  renaming or moving it looks like a new photo and the old copy is cleaned up.
- Each photo is written atomically: a copy that fails part-way is discarded and retried next
  pass. Files that vanished from the NAS are removed from the frame.
- Photos are fetched one at a time. A single core cannot decode two 12MP originals at once
  without stalling the slideshow, so a first sync of a large collection is slow on purpose.

## Sizing and speed

**Long edge limit for synced images** (`library.downscale_max_edge`, default 1920 px) shrinks each
photo before it is stored, using the same Full HD cap as browser uploads so a 12MP original does not
cost extra decode time on an ARMv6 board. Photos that already fit are stored untouched, `0` keeps originals,
and anything above 12 megapixels is skipped rather than decoded. A 4000×3000 frame sits exactly at
that cap: it decodes to about 18MB of YCbCr and is scaled on those planes, so the ~46MB RGBA copy an
earlier version needed is gone.

A NAS album therefore needs no separate "optimised for Pi" copy of your library. Leave the
setting at its default unless you plan to reuse the images directory some other way.

## When it does not work

| Symptom                                             | Check                                                                                                                                                                         |
| --------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The album stays at 0 photos                         | Backend really is **Mounted folder (NAS)** or **WebDAV server**, not **Local uploads**. Press **Sync now**.                                                                   |
| Mounted folder empty although the NAS has photos    | `mount \| grep nas` and `sudo -u <service user> ls /mnt/nas/Photos`. An empty `ls` after a late boot means the mount failed; run `sudo mount -a` and read its error.          |
| `mount error(13): Permission denied`                | Wrong user or share name, or the NAS wants a different SMB dialect: try `vers=3.0`, then `vers=2.0`.                                                                          |
| `mount error(95): Operation not supported`          | An old NAS speaking SMB1: add `vers=1.0`, and enable SMB1 on the NAS if it is off.                                                                                            |
| `ls` on the mount point hangs                       | The `nofail`/`_netdev` options are missing, so the frame waits for a NAS that is not there. Re-edit `fstab`.                                                                  |
| Some photos missing                                 | They are PNG, HEIC or RAW, or the NAS returns a non-JPEG content type. Convert to JPEG.                                                                                       |
| The first sync takes a very long time               | Narrow the folder: point it at a subfolder, or lower **Subfolder depth**. Every photo is fetched and re-encoded one at a time.                                                |
| A renamed photo appears twice                       | The old copy is removed on the next sync; the path is the identity, so a rename is a new photo until then.                                                                    |
| WebDAV reports 401 or 403                           | Wrong password, or the account cannot run a listing (`PROPFIND`) on that collection.                                                                                          |
| WebDAV lists nothing although a browser shows files | The URL points above or below the collection, or a reverse proxy rewrites paths. Use the URL whose listing the browser can show, and leave **Subfolder** empty while testing. |
| Sync fails with a certificate error                 | `https://` with a self-signed certificate: install a trusted certificate, or mount the share instead.                                                                         |

The status card keeps the last error until a sync succeeds, so a NAS that comes back after a power
cut clears itself on the next pass. Nothing else needs restarting.

## Limits worth knowing

- No photo-count cap, and 4 folder levels by default (up to 32). The depth limit is there so a
  misconfigured path cannot walk an entire file server on a single-core frame.
- 50MB per photo. The cap is shared with uploads.
- Symbolic links inside a mounted folder are skipped, which keeps a mount point from looping back
  into itself.
- WebDAV reads exactly what the collection lists, one request per folder, and gives up on a
  listing that takes longer than 30 seconds.

Every key is documented in the [configuration reference](/reference/configuration/), and the
Images page itself in [Photos](/manual/photos/).
