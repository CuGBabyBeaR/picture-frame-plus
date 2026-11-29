package localdir_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/MateEke/picture-frame/internal/library"
	"github.com/MateEke/picture-frame/internal/library/adapter/localdir"
	"github.com/MateEke/picture-frame/internal/testutil"
)

// tree writes files (path -> contents) under a fresh temp dir.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return root
}

func list(t *testing.T, a *localdir.Album) []library.Asset {
	t.Helper()
	assets, err := a.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return assets
}

func TestListReadsNestedJpegs(t *testing.T) {
	root := tree(t, map[string]string{
		"2024/05/旅行 照片 (1).JPG": "a",
		"2024/05/deep/pic.jpeg": "b",
		"top.JPG":               "c",
		"notes.txt":             "not an image",
		"icon.png":              "png is not imported",
	})
	a, err := localdir.New(localdir.Config{Dir: root, Recursive: true, Logger: testutil.NopLogger()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	assets := list(t, a)
	if len(assets) != 3 {
		t.Fatalf("got %d assets, want 3 (only jpg/jpeg)", len(assets))
	}
}

func TestIDsAndVersionsMatchTheSyncerGrammar(t *testing.T) {
	root := tree(t, map[string]string{"a/x.JPG": "x", "b/y.jpg": "y"})
	a, _ := localdir.New(localdir.Config{Dir: root, Recursive: true, Logger: testutil.NopLogger()})
	for _, asset := range list(t, a) {
		if len(asset.ID) != 36 {
			t.Errorf("id %q is %d chars, want 36", asset.ID, len(asset.ID))
		}
		if strings.Trim(asset.ID, "0123456789abcdef") != "" {
			t.Errorf("id %q must be hex only", asset.ID)
		}
		if asset.Version == "" || strings.Trim(asset.Version, "0123456789abcdef") != "" {
			t.Errorf("version %q must be non-empty hex only", asset.Version)
		}
		// The syncer deletes anything its scanner does not recognise, so this
		// name must round-trip through the filename grammar.
		if name := library.SyncedFilename(asset); !library.IsSyncedName(name) {
			t.Errorf("SyncedFilename(%+v) = %q, which the syncer would not recognise", asset, name)
		}
	}
}

func TestNonRecursiveOnlyScansTopLevel(t *testing.T) {
	root := tree(t, map[string]string{"top.JPG": "a", "sub/nested.JPG": "b"})
	a, _ := localdir.New(localdir.Config{Dir: root, Recursive: false, Logger: testutil.NopLogger()})
	if got := list(t, a); len(got) != 1 {
		t.Errorf("got %d assets, want 1 (subdirectories ignored)", len(got))
	}
}

func TestMaxDepthStopsDescent(t *testing.T) {
	root := tree(t, map[string]string{
		"top.JPG":         "a",
		"one/pic.JPG":     "b",
		"one/two/pic.JPG": "c",
	})
	a, _ := localdir.New(localdir.Config{Dir: root, Recursive: true, MaxDepth: 1, Logger: testutil.NopLogger()})
	if got := list(t, a); len(got) != 2 {
		t.Errorf("got %d assets, want 2 at depth<=1", len(got))
	}
}

func TestFetchReturnsFileContents(t *testing.T) {
	root := tree(t, map[string]string{"a/one.JPG": "hello"})
	a, _ := localdir.New(localdir.Config{Dir: root, Recursive: true, Logger: testutil.NopLogger()})
	assets := list(t, a)

	body, err := a.Fetch(context.Background(), assets[0].ID)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != "hello" {
		t.Errorf("got %q, want the file contents", data)
	}
}

func TestFetchRejectsUnknownID(t *testing.T) {
	root := tree(t, map[string]string{"a.JPG": "x"})
	a, _ := localdir.New(localdir.Config{Dir: root, Logger: testutil.NopLogger()})
	if _, err := a.Fetch(context.Background(), "deadbeef"); err == nil {
		t.Error("expected an error for an id that was never listed")
	}
}

func TestVersionMovesWhenTheFileChanges(t *testing.T) {
	root := tree(t, map[string]string{"a.JPG": "one"})
	a, _ := localdir.New(localdir.Config{Dir: root, Logger: testutil.NopLogger()})
	first := list(t, a)[0]

	if err := os.WriteFile(filepath.Join(root, "a.JPG"), []byte("a longer body"), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(filepath.Join(root, "a.JPG"), later, later); err != nil {
		t.Fatal(err)
	}
	second := list(t, a)[0]

	if first.ID != second.ID {
		t.Errorf("id changed on edit: %q -> %q (identity is the relative path)", first.ID, second.ID)
	}
	if first.Version == second.Version {
		t.Error("version did not change after the file was edited")
	}
}

func TestRenameYieldsANewAsset(t *testing.T) {
	root := tree(t, map[string]string{"old.JPG": "x"})
	a, _ := localdir.New(localdir.Config{Dir: root, Logger: testutil.NopLogger()})
	before := list(t, a)[0]

	if err := os.Rename(filepath.Join(root, "old.JPG"), filepath.Join(root, "new.JPG")); err != nil {
		t.Fatal(err)
	}
	after := list(t, a)[0]
	if before.ID == after.ID {
		t.Error("renaming should produce a new id, so the old copy is cleaned up")
	}
}

func TestMaxFilesBreachesAsError(t *testing.T) {
	root := tree(t, map[string]string{"a.JPG": "a", "b.JPG": "b", "c.JPG": "c"})
	a, _ := localdir.New(localdir.Config{Dir: root, MaxFiles: 2, Logger: testutil.NopLogger()})
	_, err := a.List(context.Background())
	if err == nil || !strings.Contains(err.Error(), "more than 2 images") {
		t.Fatalf("err = %v, want a cap breach (a partial list would delete photos)", err)
	}
}

func TestMissingDirectoryIsAnError(t *testing.T) {
	a, err := localdir.New(localdir.Config{Dir: filepath.Join(t.TempDir(), "gone"), Logger: testutil.NopLogger()})
	if err != nil {
		t.Fatalf("New must not require the dir to exist: %v", err)
	}
	if _, err := a.List(context.Background()); err == nil {
		t.Error("expected a sync error when the folder is missing")
	}
}

func TestNewRejectsEmptyDir(t *testing.T) {
	if _, err := localdir.New(localdir.Config{Dir: "   "}); err == nil {
		t.Error("expected an error for an empty dir")
	}
}

func TestSymlinksAreSkipped(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks needs privileges on Windows")
	}
	root := tree(t, map[string]string{"real/pic.JPG": "x", "target/other.JPG": "y"})
	if err := os.Symlink(filepath.Join(root, "target"), filepath.Join(root, "real", "link")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	a, _ := localdir.New(localdir.Config{Dir: root, Recursive: true, Logger: testutil.NopLogger()})
	if got := list(t, a); len(got) != 2 {
		t.Errorf("got %d assets, want 2 (a linked directory must not be followed)", len(got))
	}
}
