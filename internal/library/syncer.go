package library

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/MateEke/picture-frame/internal/redact"
)

// Syncer reconciles a RemoteAlbum with a local directory and Library on a tick.
// Files are named "<asset-id>-<version>.jpg" so an edit upstream (new version)
// becomes a new local file: old version deleted, new version downloaded.
type Syncer struct {
	log      *slog.Logger
	remote   RemoteAlbum
	lib      *Library
	root     *os.Root
	interval time.Duration
	advance  Advancer
	trigger  chan struct{}
	aspect   *AspectStore // optional: caches per-image dimensions
	// downscale, when set, rewrites each download to a bounded edge; nil keeps
	// the historic byte-for-byte copy.
	downscale *DownscaleConfig
	// gate, when set, delays the first sync until the kiosk is up; nil syncs at once.
	gate StartGate

	mu     sync.Mutex
	status Status
}

// SyncerOption configures optional Syncer collaborators.
type SyncerOption func(*Syncer)

// WithAspectStore records downloaded dimensions and clears them on removal.
func WithAspectStore(a *AspectStore) SyncerOption {
	return func(s *Syncer) { s.aspect = a }
}

// WithDownscale bounds the pixels each downloaded image may keep. Syncs run
// serially, so at most one photo is decoded at a time on a single-core board.
func WithDownscale(cfg DownscaleConfig) SyncerOption {
	return func(s *Syncer) { s.downscale = &cfg }
}

// StartGate holds the first sync back until the frame has drawn a page.
//
// A single-core board cannot decode a 12MP photo and paint the kiosk at the same
// time: the decode wins, WebKit's subresource loads miss their timers, and the
// panel stays dark until the sync finishes. Waiting for the first heartbeat
// keeps the two apart without delaying later syncs.
type StartGate interface {
	// WaitReady blocks until the frame is ready, or until ctx is cancelled.
	// Implementations are expected to give up on their own after a bounded wait,
	// so a frame with no kiosk (or a wedged one) still syncs.
	WaitReady(ctx context.Context)
}

// WithStartGate delays the first sync until gate reports the frame is up.
func WithStartGate(gate StartGate) SyncerOption {
	return func(s *Syncer) { s.gate = gate }
}

// Status reports the latest sync outcome for the admin UI.
type Status struct {
	LastSync   time.Time
	AssetCount int
	LastError  string
}

// SyncerStatus is the read-and-trigger surface over a Syncer. Callers that may
// hold no syncer (the fs backend) keep it behind this interface so a nil syncer
// reads as a nil interface rather than a typed-nil.
type SyncerStatus interface {
	Status() Status
	Trigger()
}

// Advancer is the slideshow hook: Next starts a paused slideshow, Refresh rebuilds
// its plan and republishes after a sync changed the asset set.
type Advancer interface {
	Next()
	Refresh()
}

func NewSyncer(log *slog.Logger, remote RemoteAlbum, lib *Library, root *os.Root, interval time.Duration, advance Advancer, opts ...SyncerOption) *Syncer {
	// Buffered so Trigger never blocks.
	s := &Syncer{log: log, remote: remote, lib: lib, root: root, interval: interval, advance: advance, trigger: make(chan struct{}, 1)}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Run syncs immediately then on each interval (or on Trigger) until ctx is cancelled.
// With a StartGate the first sync waits for the kiosk; every later sync is unpaced.
func (s *Syncer) Run(ctx context.Context) {
	if s.gate != nil {
		s.log.Info("library: first sync waits for the kiosk")
		s.gate.WaitReady(ctx)
		if ctx.Err() != nil {
			return
		}
		s.log.Info("library: starting first sync")
	}
	s.syncOnce(ctx)
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.syncOnce(ctx)
		case <-s.trigger:
			s.syncOnce(ctx)
		}
	}
}

// Trigger requests an out-of-band sync. Non-blocking; coalesces if one is queued.
func (s *Syncer) Trigger() {
	select {
	case s.trigger <- struct{}{}:
	default:
	}
}

// Status returns the latest sync outcome. Safe from any goroutine.
func (s *Syncer) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *Syncer) setError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status.LastSync = time.Now()
	s.status.LastError = safeErrorMessage(err.Error())
}

func (s *Syncer) setOK(count int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status.LastSync = time.Now()
	s.status.AssetCount = count
	s.status.LastError = ""
}

// setPartial records a cycle where some downloads failed; the asset count
// reflects the remote, the error surfaces the per-cycle failure count.
func (s *Syncer) setPartial(count, failed int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status.LastSync = time.Now()
	s.status.AssetCount = count
	s.status.LastError = fmt.Sprintf("downloads failed: %d", failed)
}

func (s *Syncer) syncOnce(ctx context.Context) {
	remote, err := s.remote.List(ctx)
	if err != nil {
		s.log.Warn("library: remote list failed (keeping cache)", "err", err)
		s.setError(err)
		return
	}
	local, err := s.scanLocal()
	if err != nil {
		s.log.Error("library: local scan failed", "err", err)
		s.setError(err)
		return
	}
	s.cleanTmp()

	wasEmpty := s.lib.Len() == 0
	stale := local.staleAgainst(remote)
	for _, file := range stale {
		s.removeFile(file)
	}
	// The photo on screen may be one of the files just deleted; let the slideshow move
	// on immediately instead of waiting for the downloads to finish.
	if len(stale) > 0 && s.advance != nil {
		s.advance.Refresh()
	}
	added, failed := 0, 0
	for _, a := range local.missingFrom(remote) {
		if err := s.download(ctx, a); err != nil {
			s.log.Warn("library: download failed", "id", a.ID, "err", err)
			failed++
			continue
		}
		added++
	}
	if (added > 0 || len(stale) > 0) && s.aspect != nil {
		if err := s.aspect.Flush(); err != nil {
			s.log.Warn("library: flush aspect index failed", "err", err)
		}
	}
	// A cycle that replaces assets renames them (the version is part of the name), so
	// the slideshow's plan points at files that no longer exist. The library is also
	// empty for a moment between the stale removals and the downloads, which pauses
	// the slideshow; nothing else would ever resume it. Both need an explicit poke.
	if s.advance != nil {
		switch {
		case wasEmpty && added > 0:
			s.advance.Next()
		case added > 0 || len(stale) > 0:
			s.advance.Refresh()
		}
	}
	if failed > 0 {
		s.setPartial(len(remote), failed)
	} else {
		s.setOK(len(remote))
	}
}

// localFile is the parsed form of a synced filename.
type localFile struct {
	name    string
	id      string
	version string
}

type localSet []localFile

func (ls localSet) byID() map[string]localFile {
	index := make(map[string]localFile, len(ls))
	for _, f := range ls {
		index[f.id] = f
	}
	return index
}

// staleAgainst returns local files whose ID is gone from remote or whose
// version differs from the remote one.
func (ls localSet) staleAgainst(remote []Asset) []localFile {
	want := make(map[string]string, len(remote))
	for _, a := range remote {
		want[a.ID] = a.Version
	}
	var out []localFile
	for _, f := range ls {
		if v, ok := want[f.id]; !ok || v != f.version {
			out = append(out, f)
		}
	}
	return out
}

// missingFrom returns remote assets that are absent locally (or stale, since
// the stale version is also deleted in the same cycle).
func (ls localSet) missingFrom(remote []Asset) []Asset {
	have := ls.byID()
	var out []Asset
	for _, a := range remote {
		if f, ok := have[a.ID]; !ok || f.version != a.Version {
			out = append(out, a)
		}
	}
	return out
}

var syncedNameRe = regexp.MustCompile(`^([0-9a-f-]{36})-([0-9a-f]+)\.jpg$`)

func (s *Syncer) scanLocal() (localSet, error) {
	d, err := s.root.OpenFile(".", os.O_RDONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("open dir: %w", err)
	}
	defer d.Close()
	entries, err := d.ReadDir(-1)
	if err != nil {
		return nil, fmt.Errorf("read dir: %w", err)
	}
	var out localSet
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		match := syncedNameRe.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		out = append(out, localFile{name: entry.Name(), id: match[1], version: match[2]})
	}
	return out, nil
}

// cleanTmp removes leftover .tmp files from a previous crash.
func (s *Syncer) cleanTmp() {
	d, err := s.root.OpenFile(".", os.O_RDONLY, 0)
	if err != nil {
		s.log.Debug("library: cleanTmp open failed", "err", err)
		return
	}
	defer d.Close()
	entries, err := d.ReadDir(-1)
	if err != nil {
		s.log.Debug("library: cleanTmp read failed", "err", err)
		return
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".tmp") {
			_ = s.root.Remove(e.Name())
		}
	}
}

func (s *Syncer) removeFile(f localFile) {
	if err := s.root.Remove(f.name); err != nil && !errors.Is(err, os.ErrNotExist) {
		s.log.Warn("library: delete failed", "name", f.name, "err", err)
		return
	}
	s.lib.Remove(f.name)
	if s.aspect != nil {
		s.aspect.Delete(f.name)
	}
}

func (s *Syncer) download(ctx context.Context, a Asset) error {
	name := SyncedFilename(a)
	tmp := name + ".tmp"
	if err := s.writeAtomic(ctx, a.ID, tmp, name); err != nil {
		_ = s.root.Remove(tmp)
		return err
	}
	s.lib.Add(name)
	if s.aspect != nil {
		// Decode the preview, not remote EXIF: the preview has orientation baked in,
		// so its dimensions are the displayed aspect (EXIF reports raw, pre-rotation).
		if w, h := ImageDimensions(s.root, name); w > 0 && h > 0 {
			s.aspect.Set(name, w, h)
		}
	}
	return nil
}

// maxAssetBytes caps a single download to bound disk + memory in case the
// remote returns an unexpectedly large response. Matches the upload limit so
// fs and remote backends share the same per-asset ceiling.
const maxAssetBytes int64 = 50 << 20

func (s *Syncer) writeAtomic(ctx context.Context, id, tmp, final string) error {
	body, err := s.remote.Fetch(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	defer body.Close()
	f, err := s.root.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create tmp: %w", err)
	}
	if err := s.writeAsset(id, body, f); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close tmp: %w", err)
	}
	if err := s.root.Rename(tmp, final); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}

// writeAsset streams one download into f, optionally downscaled first. Without
// a downscale config this is the historic byte-for-byte copy, so fs/immich
// libraries behave exactly as before.
func (s *Syncer) writeAsset(id string, body io.Reader, f *os.File) error {
	if s.downscale == nil {
		n, err := io.Copy(f, io.LimitReader(body, maxAssetBytes+1))
		if err != nil {
			return fmt.Errorf("copy: %w", err)
		}
		if n > maxAssetBytes {
			return fmt.Errorf("asset exceeds %d bytes", maxAssetBytes)
		}
		return nil
	}
	// The cap is enforced before decoding: a 50MB response must not turn into a
	// 48MB RGBA buffer on top of the bytes already held.
	data, err := io.ReadAll(io.LimitReader(body, maxAssetBytes+1))
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	if int64(len(data)) > maxAssetBytes {
		return fmt.Errorf("asset exceeds %d bytes", maxAssetBytes)
	}
	out := data
	rewritten, reason, err := DownscaleBytes(data, *s.downscale)
	switch {
	case err != nil:
		// One undecodable photo must not block the album: keep the original and
		// let the kiosk deal with it, rather than retrying every cycle.
		s.log.Warn("library: downscale failed, keeping original", "id", id, "err", err)
	case reason == SkipPixelGuard:
		s.log.Warn("library: image above the pixel guard, keeping original", "id", id)
	case reason != SkipNone:
		s.log.Debug("library: downscale skipped", "id", id, "reason", string(reason))
	default:
		out = rewritten
	}
	if _, err := f.Write(out); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

// safeErrorMessage redacts filesystem paths and caps length so server-side error
// strings stay UI-safe and bounded.
func safeErrorMessage(s string) string { return redact.Path(s) }

// SyncedFilename returns the canonical local name for an asset. Panics on an
// empty Version, which would produce an unparseable name and loop in the diff.
func SyncedFilename(a Asset) string {
	if a.Version == "" {
		panic("library: SyncedFilename requires non-empty Version")
	}
	return a.ID + "-" + a.Version + ".jpg"
}

// IsSyncedName reports whether name matches the synced-file pattern.
func IsSyncedName(name string) bool {
	return syncedNameRe.MatchString(strings.ToLower(name))
}
