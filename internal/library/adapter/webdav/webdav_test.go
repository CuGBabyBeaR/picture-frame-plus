package webdav

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// davFile is one file served by the fake WebDAV server.
type davFile struct {
	data []byte
	mod  time.Time
	etag string
}

// davServer is a minimal WebDAV server: PROPFIND (Depth 0/1) plus GET over an
// in-memory tree. It is enough to exercise everything the adapter relies on and
// deliberately dumb about anything else, so unsupported verbs are visible.
type davServer struct {
	mu    sync.Mutex
	root  string // e.g. "/dav/"
	files map[string]davFile
	user  string
	pass  string
	// rewriteHref, when set, replaces the href prefix in listings — emulates a
	// reverse proxy that reports paths outside the collection.
	rewriteHref string
	// failStatus, when non-zero, is returned for every PROPFIND.
	failStatus int
}

func newDAVServer(t *testing.T) *davServer {
	t.Helper()
	s := &davServer{root: "/dav/", files: map[string]davFile{}}
	return s
}

func (s *davServer) put(path string, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[s.root+strings.TrimPrefix(path, "/")] = davFile{
		data: data,
		mod:  time.Unix(1700000000, 0).UTC(),
		etag: fmt.Sprintf(`"%d"`, len(data)),
	}
}

func (s *davServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.user != "" {
		u, p, ok := r.BasicAuth()
		if !ok || u != s.user || p != s.pass {
			w.Header().Set("WWW-Authenticate", `Basic realm="dav"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.Method {
	case http.MethodGet:
		f, ok := s.files[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("ETag", f.etag)
		_, _ = w.Write(f.data)
	case "PROPFIND":
		if s.failStatus != 0 {
			w.WriteHeader(s.failStatus)
			return
		}
		dir := r.URL.Path
		if !strings.HasSuffix(dir, "/") {
			dir += "/"
		}
		paths := []string{dir}
		if r.Header.Get("Depth") != "0" {
			paths = append(paths, s.children(dir)...)
		}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.WriteHeader(http.StatusMultiStatus)
		_, _ = io.WriteString(w, s.multistatus(paths))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *davServer) children(dir string) []string {
	seen := map[string]bool{}
	var out []string
	for p := range s.files {
		if !strings.HasPrefix(p, dir) {
			continue
		}
		rest := strings.TrimPrefix(p, dir)
		if i := strings.Index(rest, "/"); i >= 0 {
			child := dir + rest[:i+1]
			if !seen[child] {
				seen[child] = true
				out = append(out, child)
			}
			continue
		}
		if rest != "" {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func (s *davServer) multistatus(paths []string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?><D:multistatus xmlns:D="DAV:">`)
	for _, p := range paths {
		href := p
		if s.rewriteHref != "" {
			href = s.rewriteHref + strings.TrimPrefix(p, s.root)
		}
		b.WriteString(`<D:response><D:href>` + escape(href) + `</D:href><D:propstat><D:prop>`)
		if strings.HasSuffix(p, "/") {
			b.WriteString(`<D:resourcetype><D:collection/></D:resourcetype>`)
		} else {
			f := s.files[p]
			b.WriteString(`<D:resourcetype/>`)
			fmt.Fprintf(&b, `<D:getcontentlength>%d</D:getcontentlength>`, len(f.data))
			fmt.Fprintf(&b, `<D:getlastmodified>%s</D:getlastmodified>`,
				f.mod.Format(http.TimeFormat))
			fmt.Fprintf(&b, `<D:getetag>%s</D:getetag>`, escape(f.etag))
			fmt.Fprintf(&b, `<D:getcontenttype>%s</D:getcontenttype>`, contentType(p))
		}
		b.WriteString(`</D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat></D:response>`)
	}
	b.WriteString(`</D:multistatus>`)
	return b.String()
}

func contentType(p string) string {
	switch strings.ToLower(pathExt(p)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".txt":
		return "text/plain"
	default:
		return "application/octet-stream"
	}
}

func pathExt(p string) string {
	if i := strings.LastIndex(p, "."); i >= 0 {
		return p[i:]
	}
	return ""
}

func escape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// albumOver starts an Album pointed at the fake server's collection.
func albumOver(t *testing.T, srv *davServer, mutate func(*Config)) *Album {
	t.Helper()
	hs := httptest.NewServer(srv)
	t.Cleanup(hs.Close)
	cfg := Config{URL: hs.URL + srv.root}
	if mutate != nil {
		mutate(&cfg)
	}
	a, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a
}

func TestListWalksFoldersAndKeepsOnlyJPEGs(t *testing.T) {
	srv := newDAVServer(t)
	srv.put("a.jpg", []byte("aaa"))
	srv.put("sub/b.JPG", []byte("bbb"))
	srv.put("sub/deep/c.jpeg", []byte("ccc"))
	srv.put("sub/skip.png", []byte("png"))
	srv.put("notes.txt", []byte("txt"))
	a := albumOver(t, srv, nil)

	assets, err := a.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(assets) != 3 {
		t.Fatalf("assets: got %d, want 3 (%+v)", len(assets), assets)
	}
	for _, asset := range assets {
		if len(asset.ID) != idLen {
			t.Errorf("id %q: length %d, want %d", asset.ID, len(asset.ID), idLen)
		}
		if asset.Version == "" {
			t.Errorf("id %q: empty version", asset.ID)
		}
	}
	// IDs are path-derived, so the same tree twice yields the same names.
	again, err := a.List(context.Background())
	if err != nil {
		t.Fatalf("second List: %v", err)
	}
	if fmt.Sprint(assets) != fmt.Sprint(again) {
		t.Errorf("IDs are not stable:\nfirst  %+v\nsecond %+v", assets, again)
	}
}

func TestFetchStreamsTheListedFile(t *testing.T) {
	srv := newDAVServer(t)
	srv.put("sub/b.JPG", []byte("bbb"))
	a := albumOver(t, srv, nil)

	assets, err := a.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	body, err := a.Fetch(context.Background(), assets[0].ID)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	defer body.Close()
	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "bbb" {
		t.Errorf("body: got %q, want %q", got, "bbb")
	}
}

func TestVersionTracksContentChanges(t *testing.T) {
	srv := newDAVServer(t)
	srv.put("a.jpg", []byte("aaa"))
	a := albumOver(t, srv, nil)

	first, err := a.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	// Same size, new ETag and modification time: the token must still move.
	srv.mu.Lock()
	srv.files["/dav/a.jpg"] = davFile{
		data: []byte("aab"),
		mod:  time.Unix(1700000999, 0).UTC(),
		etag: `"new"`,
	}
	srv.mu.Unlock()

	second, err := a.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if first[0].Version == second[0].Version {
		t.Errorf("version did not move after an edit: %q", first[0].Version)
	}
	if first[0].ID != second[0].ID {
		t.Errorf("id moved with the content: %q -> %q", first[0].ID, second[0].ID)
	}
}

func TestMaxDepthStopsWalking(t *testing.T) {
	srv := newDAVServer(t)
	srv.put("a.jpg", []byte("aaa"))
	srv.put("one/b.jpg", []byte("bbb"))
	srv.put("one/two/c.jpg", []byte("ccc"))
	a := albumOver(t, srv, func(c *Config) { c.MaxDepth = 1 })

	assets, err := a.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(assets) != 2 {
		t.Errorf("assets: got %d, want 2 (root + one level)", len(assets))
	}
}

func TestMaxFilesAbortsTheCycle(t *testing.T) {
	srv := newDAVServer(t)
	srv.put("a.jpg", []byte("a"))
	srv.put("b.jpg", []byte("b"))
	a := albumOver(t, srv, func(c *Config) { c.MaxFiles = 1 })

	// A truncated list would make the syncer delete the rest of the album, so
	// the cap must be a hard error rather than a silent stop.
	if _, err := a.List(context.Background()); err == nil {
		t.Fatal("List: expected an error above the file cap")
	}
}

func TestListRejectsBadCredentials(t *testing.T) {
	srv := newDAVServer(t)
	srv.user, srv.pass = "me", "secret"
	srv.put("a.jpg", []byte("aaa"))
	a := albumOver(t, srv, func(c *Config) { c.Username = "me"; c.Password = "wrong" })

	_, err := a.List(context.Background())
	if err == nil {
		t.Fatal("List: expected an auth error")
	}
	if !strings.Contains(err.Error(), "unauthorized") {
		t.Errorf("error: %q, want it to mention unauthorized", err)
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "wrong") {
		t.Errorf("error leaks the password: %q", err)
	}
}

func TestListUsesConfiguredCredentials(t *testing.T) {
	srv := newDAVServer(t)
	srv.user, srv.pass = "me", "secret"
	srv.put("a.jpg", []byte("aaa"))
	a := albumOver(t, srv, func(c *Config) { c.Username = "me"; c.Password = "secret" })

	if _, err := a.List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
}

func TestSubdirNarrowsTheCollection(t *testing.T) {
	srv := newDAVServer(t)
	srv.put("photos/a.jpg", []byte("aaa"))
	srv.put("other/b.jpg", []byte("bbb"))
	a := albumOver(t, srv, func(c *Config) { c.Subdir = "photos" })

	if got, want := a.URL(), srvURL(t, a)+srv.root+"photos/"; got != want {
		t.Errorf("URL: got %q, want %q", got, want)
	}
	assets, err := a.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(assets) != 1 {
		t.Errorf("assets: got %d, want 1 (only the photos folder)", len(assets))
	}
}

func TestNonWebDAVServerIsReported(t *testing.T) {
	srv := newDAVServer(t)
	srv.failStatus = http.StatusMethodNotAllowed
	a := albumOver(t, srv, nil)

	_, err := a.List(context.Background())
	if err == nil {
		t.Fatal("List: expected an error")
	}
	if !strings.Contains(err.Error(), "PROPFIND") {
		t.Errorf("error: %q, want it to mention PROPFIND", err)
	}
}

func TestMissingCollectionIsReported(t *testing.T) {
	srv := newDAVServer(t)
	srv.failStatus = http.StatusNotFound
	a := albumOver(t, srv, nil)

	_, err := a.List(context.Background())
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("List: got %v, want a not-found error", err)
	}
}

func TestRewrittenHrefsAreReportedNotSilentlyEmpty(t *testing.T) {
	srv := newDAVServer(t)
	srv.put("a.jpg", []byte("aaa"))
	srv.rewriteHref = "/elsewhere/"
	a := albumOver(t, srv, nil)

	_, err := a.List(context.Background())
	if err == nil {
		t.Fatal("List: expected an error when every href misses the collection")
	}
	if !strings.Contains(err.Error(), "hrefs outside") {
		t.Errorf("error: %q, want it to explain the href mismatch", err)
	}
}

func TestFetchUnknownAsset(t *testing.T) {
	srv := newDAVServer(t)
	a := albumOver(t, srv, nil)
	if _, err := a.Fetch(context.Background(), "nope"); err == nil {
		t.Fatal("Fetch: expected an error for an unknown id")
	}
}

func TestCanceledContextStopsListing(t *testing.T) {
	srv := newDAVServer(t)
	srv.put("a.jpg", []byte("aaa"))
	a := albumOver(t, srv, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := a.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("List: got %v, want context.Canceled", err)
	}
}

func TestNewRejectsBadConfig(t *testing.T) {
	cases := map[string]Config{
		"empty":         {},
		"ftp scheme":    {URL: "ftp://nas/photos"},
		"no host":       {URL: "https:///photos"},
		"with userinfo": {URL: "https://me:secret@nas/photos"},
	}
	for name, cfg := range cases {
		if _, err := New(cfg); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// srvURL recovers the server base URL from the album under test.
func srvURL(t *testing.T, a *Album) string {
	t.Helper()
	u := a.base
	return u.Scheme + "://" + u.Host
}
