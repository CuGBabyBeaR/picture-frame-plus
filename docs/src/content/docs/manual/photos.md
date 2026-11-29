---
title: Photos
description: Add and manage the photos on the frame, from local uploads or a synced Immich album.
---

The **Images** page is where the frame's photos live. What it shows depends on the photo library
backend: local files you upload, a synced [Immich](https://immich.app) album, a folder mounted from
a NAS, or a WebDAV collection. You pick the backend in **Settings → Photo library** (see
[Configuration basics](/getting-started/configuration/)).

## Local photos

With the default **local files** backend, you upload and manage photos here directly.

![The Photos page with the local-files backend: an upload area above the photo grid](../../../assets/screenshots/photos-local.png)

### Uploading

Drag image files onto the upload area, or click it to pick them. A single photo opens a quick
cropper.

![The cropper: aspect-ratio choices, a framed photo, and the upload options below](../../../assets/screenshots/cropper.png)

Choose an aspect ratio for the screen (16:9 by default, or 9:16, 4:3, and 1:1), then drag and
zoom to frame the shot. The cropper remembers your last ratio. **Upload** stores the cropped
result, so large camera files shrink to what the screen shows.

To keep the whole photo, choose **Upload without cropping**: it saves the image uncropped,
scaled down to fit. Either way the frame stores a JPEG.

### Adding several at once

Pick or drag more than one photo and the cropper is skipped: every photo is added uncropped,
scaled to fit, the same as **Upload without cropping** does for one. The upload area counts them
off as they go, and **Stop** ends the batch, keeping whatever has already been added.

Up to 200 photos at a time. Select more than that and none of them are added, so pick fewer and
go again.

Photos go up one at a time over your network, so a large batch takes a while, and the grid fills
in once the batch finishes. A photo that cannot be added, whether the browser fails to read it or
the frame turns it down, is skipped and named at the end, so you can add just those again. If the
frame stops responding altogether, the batch gives up rather than working through the rest.

### Managing the grid

Uploaded photos appear in the grid below. The one currently on the frame is marked with an
**On screen** badge. Hover a photo for a delete button, or click it to open a larger preview.

To remove several at once, use **Select**, tick the photos you want gone, and **Delete** them
in one step. Both single and bulk deletes ask for confirmation first.

![Select mode: several photos ticked, with a Delete button for the whole batch](../../../assets/screenshots/bulk-delete.png)

### Arranging the order

**Arrange** sets the order photos play in. Click it, then reorder the grid: drag a photo to a new
spot, or use the buttons on each one to move it up, down, to the start, or to the end. **Done**
saves the arrangement.

![Arrange mode: each photo carries move buttons, with Done in the corner](../../../assets/screenshots/photos-arrange.png)

The order you set is what plays when **Shuffle photos** is off (see
[Slideshow & display](/manual/slideshow-display/#the-photo-rotation)), and **Done** restarts the
frame on it right away. With shuffle on, a banner notes the order won't affect playback until you
turn shuffle off. New uploads join the end. Arranging is for local photos; an Immich album keeps
its own order.

To choose which two photos appear side by side under
[split-screen pairing](/manual/slideshow-display/#split-screen-pairing), put them next to each other.

## Using Immich instead

To pull photos from [Immich](https://immich.app) rather than uploading them, switch the backend
to **immich** in **Settings → Photo library** and give it a shared-album link:

1. In Immich, create a shared link for the album you want on the frame. A password is optional.
2. Paste the share URL (and password, if any) into the Photo library settings. Either link shape
   works: `https://your-server/share/<key>`, or `https://your-server/s/<slug>` if the link has a
   custom URL.
3. Set how often the frame reconciles with the album, then save and restart.

The frame then keeps a local copy of the album in sync, and the Images page becomes read-only:

![The Photos page with Immich: a status card above the synced album](../../../assets/screenshots/immich-photos.png)

The status card shows when the album last synced and how many photos it holds. **Sync now**
reconciles immediately instead of waiting for the next interval, **Open album** jumps to the
album in Immich, and a failed sync is flagged here with the reason.

Synced photos are stored at a bounded size: **Long edge limit for synced images**
(`library.downscale_max_edge`, default 1920px) shrinks each download to that long edge, matching the
Full HD cap the browser already applies to uploads; decoding a 12MP original is what stalls a
single-core Pi.
Photos that already fit are copied untouched, and `0` keeps originals. Uploads are not affected —
the browser compresses those before they are sent.

:::note
On Immich 2.6.0 and newer, the frame exchanges the share password for a session token, so it
stays out of request URLs and server logs. Older servers fall back to sending it as a query
parameter on every request. Either way, keep your Immich server behind TLS and avoid reusing a
high-value password for the link.
:::

## Using a NAS album instead

If the photos already live on a NAS, the frame can read them from there instead of keeping its own
copy, two ways: mount the share on the Pi and point the frame at the mount point, or give it a
WebDAV collection URL. Both sync in the background every 15 minutes, store a scaled local copy, and
make the Images page read-only, exactly as the Immich backend does:

1. Mount the share or note the WebDAV URL.
2. Set the backend — **Mounted folder (NAS)** or **WebDAV server** — and fill in its fields in
   **Settings → Photo library**.
3. Save, restart when asked, and watch the status card on the Images page for the first sync.

Which of the two fits your NAS, how to mount it, and what to check when a sync finds nothing is
covered in [NAS albums](/manual/nas-album/).

## Where photos live

Local uploads and every synced album sit under the images directory (`slideshow.images_dir`,
default `images`). Each remote backend keeps its own subfolder there — `immich/`, `localdir/`,
`webdav/` — so switching backends never mixes a synced copy with your uploads, and deleting one
subfolder clears that album without touching the rest. The backend and its settings are stored
under `[library]`. Every key is documented in the
[configuration reference](/reference/configuration/).
