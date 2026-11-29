// Package localdir exposes a directory — typically an SMB/NFS share already
// mounted on the frame — as a library.RemoteAlbum, so an existing NAS photo
// folder joins the slideshow without a bespoke integration per NAS brand.
package localdir

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/MateEke/picture-frame/internal/library"
)

const (
	// DefaultMaxDepth covers the usual year/month/day trees while keeping a
	// scan cheap on a single-core board.
	DefaultMaxDepth = 4
	// DefaultMaxFiles bounds one enumeration; a mount with more images than this
	// is a configuration mistake, not a slideshow.
	DefaultMaxFiles = 20000

	// idLen matches the syncer's filename grammar, which only recognises 36
	// characters of [0-9a-f-] before the version (see syncer.syncedNameRe).
	// Anything else would be invisible to the diff and deleted as stale.
	idLen = 36
)

// imageExts are the source extensions accepted from the share. The synced copy
// is always stored as JPEG, so PNG/GIF sources are deliberately excluded rather
// than mislabelled on disk.
var imageExts = map[string]bool{".jpg": true, ".jpeg": true}

// Config configures the album.
type Config struct {
	Dir       string // folder to scan, typically a mount point
	Recursive bool   // walk subdirectories
	MaxDepth  int    // deepest subdirectory level to enter (0 => DefaultMaxDepth)
	MaxFiles  int    // enumeration cap (0 => DefaultMaxFiles)
	Logger    *slog.Logger
}

// Album implements library.RemoteAlbum over a local directory.
type Album struct {
	dir       string // absolute, resolved once so error messages stay readable
	recursive bool
	maxDepth  int
	maxFiles  int
	log       *slog.Logger

	mu   sync.Mutex
	byID map[string]string // asset ID -> path relative to dir
}

// New validates the configuration. It deliberately does not stat the directory:
// a NAS mount that is not up yet must not stop the frame from booting, so the
// failure surfaces as a sync error (and a status card) instead.
func New(cfg Config) (*Album, error) {
	dir := strings.TrimSpace(cfg.Dir)
	if dir == "" {
		return nil, errors.New("localdir: dir is required")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("localdir: resolve dir: %w", err)
	}
	a := &Album{
		dir:       abs,
		recursive: cfg.Recursive,
		maxDepth:  cfg.MaxDepth,
		maxFiles:  cfg.MaxFiles,
		log:       cfg.Logger,
	}
	if a.maxDepth <= 0 {
		a.maxDepth = DefaultMaxDepth
	}
	if a.maxFiles <= 0 {
		a.maxFiles = DefaultMaxFiles
	}
	if a.log == nil {
		a.log = slog.New(slog.DiscardHandler)
	}
	return a, nil
}

// List enumerates the album's JPEGs. The returned IDs are stable for a given
// relative path; the version token changes whenever mtime or size does, which is
// what makes the syncer re-download an edited photo and skip the rest.
//
// Any error aborts the whole enumeration on purpose: a partial list would make
// the syncer delete every photo it failed to see.
func (a *Album) List(ctx context.Context) ([]library.Asset, error) {
	fi, err := os.Stat(a.dir)
	if err != nil {
		return nil, fmt.Errorf("localdir: %w", err)
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("localdir: %s is not a directory", a.dir)
	}
	var assets []library.Asset
	byID := make(map[string]string, 256)
	if err := a.walk(ctx, "", 0, &assets, byID); err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.byID = byID
	a.mu.Unlock()
	a.log.Debug("localdir: scanned", "dir", a.dir, "images", len(assets))
	return assets, nil
}

// walk appends the images under rel (depth levels below the root).
func (a *Album) walk(ctx context.Context, rel string, depth int, assets *[]library.Asset, byID map[string]string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := a.dir
	if rel != "" {
		dir = filepath.Join(a.dir, rel)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		// A share that vanished mid-scan must fail the cycle, not shrink the album.
		return fmt.Errorf("localdir: read %s: %w", dir, err)
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		// Symlinks are skipped rather than followed: a link back into the mount
		// would loop, and one pointing outside it escapes the configured folder.
		if entry.Type()&fs.ModeSymlink != 0 {
			a.log.Debug("localdir: skipping symlink", "path", filepath.Join(rel, entry.Name()))
			continue
		}
		childRel := entry.Name()
		if rel != "" {
			childRel = filepath.Join(rel, entry.Name())
		}
		if entry.IsDir() {
			if a.recursive && depth+1 <= a.maxDepth {
				if err := a.walk(ctx, childRel, depth+1, assets, byID); err != nil {
					return err
				}
			}
			continue
		}
		if !imageExts[strings.ToLower(filepath.Ext(entry.Name()))] {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			// Same reasoning as an unreadable directory: no silent skips.
			return fmt.Errorf("localdir: stat %s: %w", childRel, err)
		}
		if len(*assets) >= a.maxFiles {
			return fmt.Errorf("localdir: more than %d images under %s; narrow the folder or raise max_files",
				a.maxFiles, a.dir)
		}
		// Use a slash-separated path for the ID so it does not depend on the
		// platform's separator, and hash rather than encode to stay filename-safe.
		id := pathID(filepath.ToSlash(childRel))
		if prev, ok := byID[id]; ok {
			a.log.Warn("localdir: id collision, skipping", "path", childRel, "already", prev)
			continue
		}
		byID[id] = childRel
		*assets = append(*assets, library.Asset{ID: id, Version: versionToken(info)})
	}
	return nil
}

// Fetch opens the image recorded for id by the last successful List.
func (a *Album) Fetch(_ context.Context, id string) (io.ReadCloser, error) {
	a.mu.Lock()
	rel, ok := a.byID[id]
	a.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("localdir: unknown asset %q", id)
	}
	f, err := os.Open(filepath.Join(a.dir, rel))
	if err != nil {
		return nil, fmt.Errorf("localdir: open %s: %w", rel, err)
	}
	return f, nil
}

// pathID derives the asset identity from the relative path, so renaming a file
// (or moving it to another folder) yields a new asset instead of colliding.
func pathID(rel string) string {
	sum := sha256.Sum256([]byte(rel))
	return hex.EncodeToString(sum[:])[:idLen]
}

// versionToken is a short, hex-only change token, which the syncer's filename
// grammar requires. Any edit to the file moves the modification time or the size.
func versionToken(fi fs.FileInfo) string {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d:%d", fi.ModTime().Unix(), fi.Size())
	return fmt.Sprintf("%016x", h.Sum64())
}
