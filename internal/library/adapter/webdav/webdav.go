// Package webdav exposes any standards-compliant WebDAV collection as a
// library.RemoteAlbum. It speaks the protocol directly with net/http and
// encoding/xml — no third-party client and no mount point — so a NAS that
// offers WebDAV works on a frame that cannot mount SMB/NFS itself.
package webdav

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/MateEke/picture-frame/internal/library"
)

const (
	// DefaultMaxDepth is how many collection levels below the configured root
	// are walked. Deeper trees are almost always a misconfigured URL.
	DefaultMaxDepth = 8
	// DefaultMaxDirs and DefaultMaxFiles bound one enumeration: a single-core
	// frame must not be able to walk a whole file server by accident.
	DefaultMaxDirs  = 5000
	DefaultMaxFiles = 20000

	// listTimeout bounds each PROPFIND. Enumerating is metadata-only, so a slow
	// response means the server is unreachable, not busy.
	listTimeout = 30 * time.Second
	// fetchTimeout bounds a whole image download. It is deliberately looser: a
	// 20MB photo over a slow uplink is not a hung server.
	fetchTimeout = 2 * time.Minute

	// idLen matches the syncer's filename grammar (see syncer.syncedNameRe),
	// which only recognises 36 characters before the version token.
	idLen = 36

	propfindBody = `<?xml version="1.0" encoding="utf-8"?>` +
		`<d:propfind xmlns:d="DAV:"><d:prop>` +
		`<d:resourcetype/><d:getcontentlength/><d:getlastmodified/>` +
		`<d:getetag/><d:getcontenttype/>` +
		`</d:prop></d:propfind>`
)

// imageExts are the extensions accepted from the server. The synced copy is
// always stored as JPEG, so PNG/GIF sources are excluded rather than mislabelled.
var imageExts = map[string]bool{".jpg": true, ".jpeg": true}

// Config configures the album.
type Config struct {
	URL      string // collection URL, http(s)
	Username string // basic auth user; empty for anonymous
	Password string // basic auth password
	Subdir   string // optional folder below URL
	HTTP     *http.Client
	Logger   *slog.Logger

	MaxDirs  int // enumeration caps (0 => defaults)
	MaxFiles int
	MaxDepth int
}

// Album implements library.RemoteAlbum over a WebDAV collection.
type Album struct {
	base     *url.URL // collection root, path always ends in "/"
	user     string
	pass     string
	listHTTP *http.Client
	getHTTP  *http.Client
	log      *slog.Logger

	maxDirs  int
	maxFiles int
	maxDepth int

	mu   sync.Mutex
	byID map[string]string // asset ID -> absolute file URL
}

// New validates the configuration. It performs no network I/O: an unreachable
// NAS must not stop the frame from booting, so the failure surfaces as a sync
// error (and a status card) instead.
func New(cfg Config) (*Album, error) {
	raw := strings.TrimSpace(cfg.URL)
	if raw == "" {
		return nil, errors.New("webdav: url is required")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("webdav: parse url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("webdav: url must be http(s), got %q", u.Scheme)
	}
	if u.Host == "" {
		return nil, errors.New("webdav: url missing host")
	}
	// Credentials in the URL would be copied into logs and backups by accident;
	// the dedicated fields are write-only over the API for the same reason.
	if u.User != nil {
		return nil, errors.New("webdav: put username/password in their own fields, not in the url")
	}
	u.RawQuery, u.Fragment = "", ""
	u.Path = joinPath(u.Path, cfg.Subdir)
	u.RawPath = ""

	a := &Album{
		base:     u,
		user:     cfg.Username,
		pass:     cfg.Password,
		listHTTP: cfg.HTTP,
		maxDirs:  cfg.MaxDirs,
		maxFiles: cfg.MaxFiles,
		maxDepth: cfg.MaxDepth,
		log:      cfg.Logger,
	}
	if a.listHTTP == nil {
		a.listHTTP = &http.Client{Timeout: listTimeout}
	}
	// Sharing the transport keeps connection reuse without inheriting the short
	// metadata timeout, which a large photo over a slow uplink would trip.
	a.getHTTP = &http.Client{Timeout: fetchTimeout}
	if cfg.HTTP != nil && cfg.HTTP.Transport != nil {
		a.getHTTP.Transport = cfg.HTTP.Transport
	}
	if a.maxDirs <= 0 {
		a.maxDirs = DefaultMaxDirs
	}
	if a.maxFiles <= 0 {
		a.maxFiles = DefaultMaxFiles
	}
	if a.maxDepth <= 0 {
		a.maxDepth = DefaultMaxDepth
	}
	if a.log == nil {
		a.log = slog.New(slog.DiscardHandler)
	}
	return a, nil
}

// URL returns the collection root actually used (URL joined with subdir).
func (a *Album) URL() string { return a.base.String() }

// List walks the collection breadth-first and returns its JPEGs. The IDs are
// stable for a given path; the version token changes whenever the server's
// ETag, size or modification time does, which is what makes the syncer
// re-download an edited photo and skip the rest.
//
// Any error aborts the whole enumeration on purpose: a partial list would make
// the syncer delete every photo it failed to see.
func (a *Album) List(ctx context.Context) ([]library.Asset, error) {
	type dir struct {
		url   *url.URL
		depth int
	}
	queue := []dir{{url: a.base, depth: 0}}
	seenDir := map[string]bool{canonicalDir(a.base): true}
	seenID := make(map[string]string, 256)
	byID := make(map[string]string, 256)
	var assets []library.Asset
	dirs := 1
	mismatched := 0

	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		cur := queue[0]
		queue = queue[1:]
		entries, err := a.propfind(ctx, cur.url)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.outside {
				// A reverse proxy that rewrites hrefs, or a server answering for a
				// different path space. Counted, and reported if nothing matched.
				mismatched++
				continue
			}
			if e.rel == "" {
				continue // the collection being listed
			}
			if e.collection {
				if cur.depth+1 > a.maxDepth {
					continue
				}
				if !seenDir[canonicalDir(e.url)] {
					seenDir[canonicalDir(e.url)] = true
					dirs++
					if dirs > a.maxDirs {
						return nil, fmt.Errorf("webdav: more than %d folders under %s; point the url at a narrower collection",
							a.maxDirs, a.base)
					}
					queue = append(queue, dir{url: e.url, depth: cur.depth + 1})
				}
				continue
			}
			if !isImage(e) {
				continue
			}
			if len(assets) >= a.maxFiles {
				return nil, fmt.Errorf("webdav: more than %d images under %s; point the url at a narrower collection",
					a.maxFiles, a.base)
			}
			id := pathID(e.rel)
			if prev, ok := seenID[id]; ok {
				a.log.Warn("webdav: id collision, skipping", "path", e.rel, "already", prev)
				continue
			}
			seenID[id] = e.rel
			byID[id] = e.url.String()
			assets = append(assets, library.Asset{ID: id, Version: e.version()})
		}
	}

	if len(assets) == 0 && mismatched > 0 {
		return nil, fmt.Errorf("webdav: server returned hrefs outside %s; check the url (a reverse proxy may rewrite paths)",
			a.base.Path)
	}

	// Deterministic order keeps the diff (and the logs) stable between runs.
	sort.Slice(assets, func(i, j int) bool { return assets[i].ID < assets[j].ID })
	a.mu.Lock()
	a.byID = byID
	a.mu.Unlock()
	a.log.Debug("webdav: enumerated", "url", a.base.String(), "images", len(assets), "folders", dirs)
	return assets, nil
}

// Fetch opens the image recorded for id by the last successful List. The URL is
// the one the server reported, so a collection behind a proxy keeps working.
func (a *Album) Fetch(ctx context.Context, id string) (io.ReadCloser, error) {
	a.mu.Lock()
	raw, ok := a.byID[id]
	a.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("webdav: unknown asset %q", id)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("webdav: parse asset url: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	a.authorize(req)
	resp, err := a.getHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("webdav: fetch %s: %w", u.Path, err)
	}
	switch resp.StatusCode {
	case http.StatusOK, http.StatusPartialContent:
		return resp.Body, nil
	case http.StatusUnauthorized, http.StatusForbidden:
		_ = resp.Body.Close()
		return nil, fmt.Errorf("webdav: fetch %s: %w", u.Path, authError(resp.StatusCode))
	default:
		_ = resp.Body.Close()
		return nil, fmt.Errorf("webdav: fetch %s: status %d", u.Path, resp.StatusCode)
	}
}

// entry is one child of a collection.
type entry struct {
	url        *url.URL
	rel        string // path relative to the collection root, slash separated
	outside    bool   // href is not below the configured collection
	collection bool
	length     string
	lastMod    string
	etag       string
	ctype      string
}

// version combines every cheap change signal the server offers, so an edit is
// noticed even on servers that reuse an ETag (or omit one).
func (e entry) version() string {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%s|%s", e.etag, e.lastMod, e.length)
	return fmt.Sprintf("%016x", h.Sum64())
}

func isImage(e entry) bool {
	if imageExts[strings.ToLower(path.Ext(e.rel))] {
		return true
	}
	// Some servers send no extension for camera uploads but do label the type.
	return strings.HasPrefix(strings.ToLower(e.ctype), "image/jpeg")
}

// propfind lists one collection's direct children (Depth: 1).
func (a *Album) propfind(ctx context.Context, dir *url.URL) ([]entry, error) {
	req, err := http.NewRequestWithContext(ctx, "PROPFIND", dir.String(), strings.NewReader(propfindBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Depth", "1")
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")
	a.authorize(req)
	resp, err := a.listHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("webdav: list %s: %w", dir.Path, err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusMultiStatus, http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("webdav: list %s: %w", dir.Path, authError(resp.StatusCode))
	case http.StatusNotFound:
		return nil, fmt.Errorf("webdav: list %s: collection not found", dir.Path)
	case http.StatusMethodNotAllowed, http.StatusNotImplemented:
		return nil, fmt.Errorf("webdav: list %s: server does not support PROPFIND (is this a WebDAV share?)", dir.Path)
	default:
		return nil, fmt.Errorf("webdav: list %s: status %d", dir.Path, resp.StatusCode)
	}
	// The body is metadata for at most a folder's worth of children; cap it so a
	// misbehaving server cannot stream gigabytes into memory.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("webdav: read listing: %w", err)
	}
	var ms multistatus
	if err := xml.Unmarshal(body, &ms); err != nil {
		return nil, fmt.Errorf("webdav: parse listing of %s: %w", dir.Path, err)
	}
	out := make([]entry, 0, len(ms.Responses))
	for _, r := range ms.Responses {
		u, err := a.resolveHref(dir, r.Href)
		if err != nil {
			a.log.Debug("webdav: skipping href", "href", r.Href, "err", err)
			continue
		}
		p := r.prop()
		rel, inside := a.relPath(u)
		out = append(out, entry{
			url:        u,
			rel:        rel,
			outside:    !inside,
			collection: p.ResourceType.isCollection() || strings.HasSuffix(strings.TrimSpace(r.Href), "/"),
			length:     p.Length,
			lastMod:    p.LastModified,
			etag:       p.ETag,
			ctype:      p.ContentType,
		})
	}
	return out, nil
}

// resolveHref turns a (possibly relative, possibly absolute-URL) href into an
// absolute URL, resolved against the collection being listed.
func (a *Album) resolveHref(dir *url.URL, href string) (*url.URL, error) {
	href = strings.TrimSpace(href)
	if href == "" {
		return nil, errors.New("empty href")
	}
	u, err := url.Parse(href)
	if err != nil {
		return nil, err
	}
	if !u.IsAbs() {
		u = dir.ResolveReference(u)
	}
	u.RawQuery, u.Fragment = "", ""
	return u, nil
}

// relPath returns the slash-separated path below the collection root, or "" for
// the root itself. inside is false when the href sits outside the collection,
// which happens behind a proxy that rewrites paths.
func (a *Album) relPath(u *url.URL) (rel string, inside bool) {
	root := a.base.Path
	if !strings.HasPrefix(root, "/") {
		root = "/" + root
	}
	p := u.Path
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if !strings.HasPrefix(p, root) {
		return "", false
	}
	return strings.TrimSuffix(strings.TrimPrefix(p, root), "/"), true
}

// canonicalDir identifies a collection for the visited set: one trailing slash,
// no query, no fragment.
func canonicalDir(u *url.URL) string {
	c := *u
	c.RawQuery, c.Fragment = "", ""
	c.Path = strings.TrimSuffix(c.Path, "/") + "/"
	c.RawPath = ""
	return c.String()
}

func (a *Album) authorize(req *http.Request) {
	if a.user != "" || a.pass != "" {
		req.SetBasicAuth(a.user, a.pass)
	}
}

// authError keeps the credentials out of error strings while telling the user
// what to fix.
func authError(status int) error {
	if status == http.StatusForbidden {
		return errors.New("access denied (check the account's read permission)")
	}
	return errors.New("unauthorized (check username/password)")
}

// pathID derives the asset identity from the relative path, so renaming a file
// (or moving it to another folder) yields a new asset instead of colliding.
func pathID(rel string) string {
	sum := sha256.Sum256([]byte(rel))
	return hex.EncodeToString(sum[:])[:idLen]
}

// joinPath appends subdir to the collection path with single slashes.
func joinPath(base, subdir string) string {
	p := strings.TrimSuffix(base, "/")
	if p == "" {
		p = "/"
	}
	sub := strings.Trim(subdir, "/")
	if sub == "" {
		return p + "/"
	}
	return p + "/" + sub + "/"
}

// multistatus is the DAV:multistatus document. Namespaces are matched by local
// name, which every mainstream server emits as "DAV:".
type multistatus struct {
	Responses []davResponse `xml:"response"`
}

type davResponse struct {
	Href     string        `xml:"href"`
	Propstat []davPropstat `xml:"propstat"`
}

// prop returns the properties from the successful propstat; servers often send
// a second, 404 propstat for the properties they do not implement.
func (r davResponse) prop() davProp {
	for _, ps := range r.Propstat {
		if ps.Status == "" || strings.Contains(ps.Status, " 200 ") || strings.HasSuffix(ps.Status, "200") {
			return ps.Prop
		}
	}
	if len(r.Propstat) > 0 {
		return r.Propstat[0].Prop
	}
	return davProp{}
}

type davPropstat struct {
	Status string  `xml:"status"`
	Prop   davProp `xml:"prop"`
}

type davProp struct {
	ResourceType davResourceType `xml:"resourcetype"`
	Length       string          `xml:"getcontentlength"`
	LastModified string          `xml:"getlastmodified"`
	ETag         string          `xml:"getetag"`
	ContentType  string          `xml:"getcontenttype"`
}

type davResourceType struct {
	Collection []struct{} `xml:"collection"`
}

func (t davResourceType) isCollection() bool { return len(t.Collection) > 0 }
