package assets

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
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
// go generate". The .claude/agents copies are compared with the whitelist
// filtered canonical bytes; every other canonical copy is compared byte for
// byte.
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
		if isFilteredAgentCopy(path) {
			want, err = FilterAgentFile(want)
			if err != nil {
				t.Errorf("filtering canonical %s: %v", path, err)
				return nil
			}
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

// isFilteredAgentCopy reports whether path is an embedded .claude/agents
// Markdown copy, which sync filters to name, description and body.
func isFilteredAgentCopy(path string) bool {
	rest, ok := strings.CutPrefix(path, ".claude/agents/")
	return ok && strings.HasSuffix(rest, ".md")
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
// copies stay canonical with filtered frontmatter, compared in
// TestTreeMatchesCanonicalCopies rather than rendered.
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
	for path := range maps.Keys(got) {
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
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if d.IsDir() && filepath.Dir(rel) == filepath.Join(".agents", "skills") {
				data, err := os.ReadFile(filepath.Join(path, "SKILL.md"))
				if err != nil || !SkillDistributed(data) {
					return fs.SkipDir
				}
			}
			if !d.Type().IsRegular() {
				return nil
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

// TestStarterMatchesCanonicalSkill fails when starter/ and the repository's
// copy of StarterSkill differ in their file sets or contents.
func TestStarterMatchesCanonicalSkill(t *testing.T) {
	embedded, err := fs.Sub(starter, "starter/"+StarterSkill)
	if err != nil {
		t.Fatal(err)
	}
	canonical := os.DirFS(filepath.Join(repoRoot(t), filepath.FromSlash(StarterSkill)))
	if got, want := readFiles(t, embedded), readFiles(t, canonical); !maps.Equal(got, want) {
		t.Errorf("starter/%s differs from the canonical root copy; run go generate ./internal/assets", StarterSkill)
	}
}

func readFiles(t *testing.T, fsys fs.FS) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, path)
		files[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestSkillDistributed covers the frontmatter-only reading of DistributeTag:
// the tag counts only inside a closed frontmatter block.
func TestSkillDistributed(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want bool
	}{
		{"tag in frontmatter", "---\nname: demo\ndescription: Does the demo.\nbonsai-distribute: true\n---\n\nBody.\n", true},
		{"crlf line endings", "---\r\nname: demo\r\nbonsai-distribute: true\r\n---\r\n", true},
		{"surrounding whitespace", "---\n  bonsai-distribute: true  \n---\n", true},
		{"only in body", "---\nname: demo\ndescription: Does the demo.\n---\n\nbonsai-distribute: true\n", false},
		{"false value", "---\nname: demo\nbonsai-distribute: false\n---\n", false},
		{"no frontmatter", "bonsai-distribute: true\n", false},
		{"unclosed frontmatter with tag", "---\nname: demo\nbonsai-distribute: true\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SkillDistributed([]byte(tt.doc)); got != tt.want {
				t.Errorf("SkillDistributed() = %v; want %v", got, tt.want)
			}
		})
	}
}

// TestLocalSkillsStayInRepo pins the untagged skills under .agents/skills as
// this repository's own: valid frontmatter, absent from the embedded tree,
// and linked under .claude/skills for Claude Code to discover them.
func TestLocalSkillsStayInRepo(t *testing.T) {
	root := repoRoot(t)
	entries, err := os.ReadDir(filepath.Join(root, ".agents", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	local := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		data, err := os.ReadFile(filepath.Join(root, ".agents", "skills", name, "SKILL.md"))
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			t.Fatal(err)
		}
		if SkillDistributed(data) {
			continue
		}
		local++
		skillMD := ".agents/skills/" + name + "/SKILL.md"
		if problems := frontmatterFileProblems(skillMD, string(data)); len(problems) > 0 {
			t.Errorf("local skill frontmatter: %v", problems)
		}
		if _, err := fs.Stat(FS(), ".agents/skills/"+name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("local skill %s is in the embedded tree (fs.Stat err = %v); untagged skills stay in this repository", name, err)
		}
		target := "../../.agents/skills/" + name
		link := filepath.Join(root, ".claude", "skills", name)
		info, err := os.Lstat(link)
		if err != nil {
			t.Errorf(".claude/skills/%s: %v", name, err)
			continue
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			got, err := os.Readlink(link)
			if err != nil {
				t.Errorf(".claude/skills/%s: %v", name, err)
				continue
			}
			if filepath.ToSlash(got) != target {
				t.Errorf(".claude/skills/%s -> %q; want %q", name, got, target)
			}
		case info.Mode().IsRegular():
			content, err := os.ReadFile(link)
			if err != nil {
				t.Errorf(".claude/skills/%s: %v", name, err)
				continue
			}
			if strings.TrimSpace(string(content)) != target {
				t.Errorf(".claude/skills/%s contains %q; want %q", name, content, target)
			}
		default:
			t.Errorf(".claude/skills/%s is neither a symlink nor a regular file", name)
		}
	}
	if local == 0 {
		t.Error("no untagged local skill under .agents/skills; expected at least one")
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
		{"marker only mention is not a line", "see " + HarnessMarker + " here\n", "", false},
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
