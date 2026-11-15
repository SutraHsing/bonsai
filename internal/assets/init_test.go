package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SutraHsing/bonsai/internal/task"
)

// wantSkills is the shipped skill set, pinned by the PRD.
var wantSkills = []string{"bonsai-finish", "bonsai-implement", "bonsai-plan", "bonsai-review", "bonsai-start", "writing-for-agents"}

func readManifest(t *testing.T, dir string) manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".bonsai", "assets.json"))
	if err != nil {
		t.Fatalf("reading assets.json: %v", err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("assets.json: %v", err)
	}
	return m
}

func diskSum(t *testing.T, dir, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func readLink(t *testing.T, dir, rel string) string {
	t.Helper()
	target, err := os.Readlink(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return target
}

// snapshotTree maps every regular file ("file:<path>", sha256) and symlink
// ("link:<path>", target) under dir, slash-separated paths.
func snapshotTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	snap := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		switch {
		case d.Type() == fs.ModeSymlink:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			snap["link:"+key] = target
		case d.Type().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			snap["file:"+key] = hex.EncodeToString(sum[:])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

// TestInitFreshProject covers AC 2: a bare directory gets the full asset
// set, a manifest that matches it file for file, and the entry links.
func TestInitFreshProject(t *testing.T) {
	dir := t.TempDir()
	res, err := Init(dir, "vtest")
	if err != nil {
		t.Fatalf("Init: %v", err)
	}

	if fi, err := os.Stat(filepath.Join(dir, ".bonsai", "tasks")); err != nil || !fi.IsDir() {
		t.Errorf(".bonsai/tasks: %v", err)
	}

	embedded, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	m := readManifest(t, dir)
	if m.Version != "vtest" {
		t.Errorf("manifest version = %q, want vtest", m.Version)
	}
	if len(m.Files) != len(embedded) || len(m.Files) == 0 {
		t.Fatalf("manifest lists %d files, want the %d embedded ones", len(m.Files), len(embedded))
	}
	installed := map[string]string{}
	for _, f := range m.Files {
		if got := diskSum(t, dir, f.Path); got != f.SHA256 {
			t.Errorf("manifest sha256 for %s does not match the installed file", f.Path)
		}
		installed[f.Path] = f.SHA256
	}
	for _, f := range embedded {
		if installed[f.Path] != f.SHA256 {
			t.Errorf("%s missing from the manifest or differing from the embedded copy", f.Path)
		}
	}
	// 10 files: 8 under .agents/skills (five phase/entry skills plus the
	// writing-for-agents trio), 2 under .claude/agents. The start command
	// is gone; the bonsai-start skill is its replacement.
	if len(m.Files) != 10 {
		t.Errorf("manifest lists %d files, want 10", len(m.Files))
	}
	for _, p := range []string{
		".claude/agents/bonsai-check.md",
		".claude/agents/bonsai-implement.md",
		".agents/skills/bonsai-start/SKILL.md",
	} {
		if _, ok := installed[p]; !ok {
			t.Errorf("manifest missing %s", p)
		}
	}
	for p := range installed {
		if strings.HasPrefix(p, ".claude/commands/") {
			t.Errorf("manifest lists %s; commands retired with the bonsai-start skill", p)
		}
	}

	if len(res.Links) != len(wantSkills) {
		t.Fatalf("%d skill links, want %d", len(res.Links), len(wantSkills))
	}
	for _, name := range wantSkills {
		rel := ".claude/skills/" + name
		if want := "../../.agents/skills/" + name; readLink(t, dir, rel) != want {
			t.Errorf("%s -> %q, want %q", rel, readLink(t, dir, rel), want)
		}
	}

	if !res.CLAUDE {
		t.Error("CLAUDE.md should have been linked")
	}
	if got := readLink(t, dir, "CLAUDE.md"); got != "AGENTS.md" {
		t.Errorf("CLAUDE.md -> %q, want AGENTS.md", got)
	}

	data, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != HarnessBlock() {
		t.Error("AGENTS.md should hold exactly the harness block when created")
	}
	if res.Agents != "created" {
		t.Errorf("Agents = %q, want created", res.Agents)
	}
}

// TestInitAgentsMD covers AC 3: the three states of a pre-existing
// AGENTS.md, with non-bonsai content preserved verbatim.
func TestInitAgentsMD(t *testing.T) {
	tests := []struct {
		name   string
		absent bool
		before string
		want   string
		action string
	}{
		{"missing", true, "", HarnessBlock(), "created"},
		{"without marker", false, "# Mine\n\nguide text\n", "# Mine\n\nguide text\n\n" + HarnessBlock(), "appended"},
		{"without marker or trailing newline", false, "# Mine", "# Mine\n\n" + HarnessBlock(), "appended"},
		{"empty file", false, "", HarnessBlock(), "appended"},
		{"already marked", false, "# Mine\n\n" + HarnessBlock(), "# Mine\n\n" + HarnessBlock(), "unchanged"},
		{"marked with custom block text", false, "# Mine\n\n" + HarnessMarker + "\ncustom harness text\n", "# Mine\n\n" + HarnessMarker + "\ncustom harness text\n", "unchanged"},
		{"marker inside code fence", false, "# Mine\n\n```\n" + HarnessMarker + "\n```\n", "# Mine\n\n```\n" + HarnessMarker + "\n```\n\n" + HarnessBlock(), "appended"},
		{"crlf-converted marker stays put", false, "# Mine\n\n" + HarnessMarker + "\r\ncustom\r\n", "# Mine\n\n" + HarnessMarker + "\r\ncustom\r\n", "unchanged"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "AGENTS.md")
			if !tt.absent {
				if err := os.WriteFile(path, []byte(tt.before), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			res, err := Init(dir, "vtest")
			if err != nil {
				t.Fatalf("Init: %v", err)
			}
			if res.Agents != tt.action {
				t.Errorf("Agents = %q, want %q", res.Agents, tt.action)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tt.want {
				t.Errorf("AGENTS.md =\n%q\nwant\n%q", data, tt.want)
			}
		})
	}
}

// TestInitCLAUDE covers AC 4: CLAUDE.md is linked only when missing.
func TestInitCLAUDE(t *testing.T) {
	t.Run("existing file untouched", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("custom\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		res, err := Init(dir, "vtest")
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		if res.CLAUDE {
			t.Error("existing CLAUDE.md should not be reported as linked")
		}
		data, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
		if err != nil || string(data) != "custom\n" {
			t.Errorf("CLAUDE.md = %q (%v), want custom\\n", data, err)
		}
		if fi, err := os.Lstat(filepath.Join(dir, "CLAUDE.md")); err != nil || !fi.Mode().IsRegular() {
			t.Errorf("CLAUDE.md should still be a regular file: %v", err)
		}
	})

	t.Run("existing symlink untouched", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Symlink("docs/AGENT.md", filepath.Join(dir, "CLAUDE.md")); err != nil {
			t.Fatal(err)
		}
		res, err := Init(dir, "vtest")
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		if res.CLAUDE {
			t.Error("existing CLAUDE.md symlink should not be replaced")
		}
		if got := readLink(t, dir, "CLAUDE.md"); got != "docs/AGENT.md" {
			t.Errorf("CLAUDE.md -> %q, want docs/AGENT.md", got)
		}
	})
}

// TestInitIdempotent covers AC 5: a rerun succeeds and rewrites to the same
// state, and files init did not write are never touched.
func TestInitIdempotent(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, "vtest"); err != nil {
		t.Fatalf("first Init: %v", err)
	}
	foreign := filepath.Join(dir, ".agents", "skills", "mine", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(foreign), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreign, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := snapshotTree(t, dir)

	res, err := Init(dir, "vtest")
	if err != nil {
		t.Fatalf("second Init: %v", err)
	}
	if res.Agents != "unchanged" {
		t.Errorf("Agents = %q, want unchanged", res.Agents)
	}
	if res.CLAUDE {
		t.Error("CLAUDE.md link should not be recreated when present")
	}
	if after := snapshotTree(t, dir); !reflect.DeepEqual(before, after) {
		t.Error("rerun with the same version changed the tree")
	}

	// A different version rewrites only the manifest's version field.
	if _, err := Init(dir, "v2"); err != nil {
		t.Fatalf("Init with new version: %v", err)
	}
	m := readManifest(t, dir)
	if m.Version != "v2" {
		t.Errorf("manifest version = %q, want v2", m.Version)
	}
	for _, f := range m.Files {
		if got := diskSum(t, dir, f.Path); got != f.SHA256 {
			t.Errorf("manifest sha256 for %s does not match the installed file after rerun", f.Path)
		}
	}
	data, err := os.ReadFile(foreign)
	if err != nil || string(data) != "mine\n" {
		t.Errorf("foreign file = %q (%v), want it untouched", data, err)
	}
}

// TestInitTaskListCoversAC7 covers AC 7: after init, the project root is
// discoverable and `bonsai task list` runs against an empty store.
func TestInitTaskListRuns(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, "vtest"); err != nil {
		t.Fatalf("Init: %v", err)
	}
	t.Chdir(dir)

	root, err := task.FindRoot()
	if err != nil {
		t.Fatalf("FindRoot: %v", err)
	}
	gotRoot, err := filepath.EvalSymlinks(root)
	wantRoot, err2 := filepath.EvalSymlinks(dir)
	if err != nil || err2 != nil || gotRoot != wantRoot {
		t.Fatalf("FindRoot() = %q, want %q", root, dir)
	}
	entries, err := task.NewStore(root).List()
	if err != nil {
		t.Fatalf("task list: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("task list = %+v, want empty", entries)
	}
}
