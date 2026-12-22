package assets

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot is two levels up: go test runs in the package directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("locating repo root: %v", err)
	}
	return root
}

// TestTreeMatchesCanonicalCopies fails when an embedded copy differs from
// its canonical root copy — the red signal for "edited the root, forgot to
// go generate".
func TestTreeMatchesCanonicalCopies(t *testing.T) {
	root := repoRoot(t)
	fsys := FS()
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || isRenderedPath(path) {
			return nil
		}
		want, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(canonicalPath(path))))
		if err != nil {
			t.Errorf("embedded %s has no canonical copy at the root: %v", path, err)
			return nil
		}
		got, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the canonical root copy; run go generate ./internal/assets", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// canonicalPath maps an embedded path to the path of its canonical root
// copy: an install path of SyncedFiles resolves to its root file, any other
// path is its own.
func canonicalPath(path string) string {
	for rootPath, installPath := range SyncedFiles {
		if path == installPath {
			return rootPath
		}
	}
	return path
}

// isRenderedPath reports whether path is a generated platform copy rather than
// a canonical root copy. Only the four rendered prefixes match: .claude/
// copies stay canonical and must still be compared byte for byte.
func isRenderedPath(path string) bool {
	return strings.HasPrefix(path, ".opencode/agents/") ||
		strings.HasPrefix(path, ".codex/agents/") ||
		strings.HasPrefix(path, ".zcode/agents/") ||
		strings.HasPrefix(path, ".minimax/agents/")
}

// TestRenderedAgentsMatchRoot pins the embedded platform renderings to what
// the root canonical agents render to right now — set and contents both, so a
// stale rendering or a deleted agent's leftovers fail too.
func TestRenderedAgentsMatchRoot(t *testing.T) {
	want, err := RenderAgentFiles(os.DirFS(repoRoot(t)))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]byte{}
	err = fs.WalkDir(FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !isRenderedPath(path) {
			return nil
		}
		data, err := fs.ReadFile(FS(), path)
		if err != nil {
			return err
		}
		got[path] = data
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path, data := range want {
		if g, ok := got[path]; !ok {
			t.Errorf("embedded rendered %s is missing; run go generate ./internal/assets", path)
		} else if !bytes.Equal(g, data) {
			t.Errorf("%s differs from the root rendering; run go generate ./internal/assets", path)
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("embedded rendered %s has no root source; run go generate ./internal/assets", path)
		}
	}
}

// TestEveryCanonicalAssetIsEmbedded fails when a root asset is missing from
// tree/ entirely (added at the root, sync never run).
func TestEveryCanonicalAssetIsEmbedded(t *testing.T) {
	root := repoRoot(t)
	embedded := map[string]bool{}
	err := fs.WalkDir(FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			embedded[path] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range SyncedDirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.Type().IsRegular() {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if !embedded[filepath.ToSlash(rel)] {
				t.Errorf("%s is not embedded; run go generate ./internal/assets", rel)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, installPath := range SyncedFiles {
		if !embedded[installPath] {
			t.Errorf("%s is not embedded; run go generate ./internal/assets", installPath)
		}
	}
}

// TestHarnessBlockMatchesAGENTSmd pins the embedded harness block to the
// marker-delimited segment of the root AGENTS.md.
func TestHarnessBlockMatchesAGENTSmd(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	seg, ok := HarnessSegment(data)
	if !ok {
		t.Fatalf("root AGENTS.md lacks the %q marker", HarnessMarker)
	}
	if seg != HarnessBlock() {
		t.Error("embedded harness block differs from the root AGENTS.md segment; run go generate ./internal/assets")
	}
}

func TestHarnessSegment(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		seg  string
		ok   bool
	}{
		{"absent", "intro\nbody\n", "", false},
		{"marker only mention is not a line", "see # Bonsai Harness Workflow Instructions here\n", "", false},
		{"marker inside code fence", "intro\n\n```\n" + HarnessMarker + "\n```\n\nguide\n", "", false},
		{"crlf marker matches", "# Mine\n\n" + HarnessMarker + "\r\ncustom\r\n", HarnessMarker + "\r\ncustom\r\n", true},
		{"marker through end", "intro\n\n" + HarnessMarker + "\nline one\nline two\n", HarnessMarker + "\nline one\nline two\n", true},
		{"marker at start", HarnessMarker + "\nbody\n", HarnessMarker + "\nbody\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seg, ok := HarnessSegment([]byte(tt.doc))
			if ok != tt.ok || seg != tt.seg {
				t.Errorf("HarnessSegment() = %q, %v; want %q, %v", seg, ok, tt.seg, tt.ok)
			}
		})
	}
}
