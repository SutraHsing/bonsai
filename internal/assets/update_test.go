package assets

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	oldHarness = HarnessMarker + "\nold harness body\n"
	newHarness = HarnessMarker + "\nnew harness body\n"
)

// newTestSet builds an injected asset set — two live skills and an agent
// file — with the manifest hashing the same contents, and the contents map
// for writing them to disk.
func newTestSet(t *testing.T) (fstest.MapFS, []File, map[string]string) {
	t.Helper()
	content := map[string]string{
		".agents/skills/keep/SKILL.md":  "keep v2\n",
		".agents/skills/fresh/SKILL.md": "fresh v1\n",
		".claude/agents/worker.md":      "worker v2\n",
	}
	src := fstest.MapFS{}
	var files []File
	for path, data := range content {
		src[path] = &fstest.MapFile{Data: []byte(data)}
		files = append(files, File{Path: path, SHA256: sha256Hex([]byte(data))})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return src, files, content
}

// writeDisk writes content at the slash path under dir.
func writeDisk(t *testing.T, dir, path, content string) {
	t.Helper()
	writeDiskAt(t, filepath.Join(dir, filepath.FromSlash(path)), content)
}

// writeDiskAt writes content to an absolute file path, creating parent
// directories as needed.
func writeDiskAt(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// readDisk reads the slash path under dir.
func readDisk(t *testing.T, dir, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// writeBaseline writes a v2 .bonsai/assets.json.
func writeBaseline(t *testing.T, dir, version, harness string, files []File) {
	t.Helper()
	data, err := json.MarshalIndent(manifest{Version: version, Harness: harness, Files: files}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeDisk(t, dir, ".bonsai/assets.json", string(data))
}

// writePlatformBaseline writes a v2 baseline carrying a platforms list.
func writePlatformBaseline(t *testing.T, dir, harness string, platforms []string, files []File) {
	t.Helper()
	data, err := json.MarshalIndent(manifest{Version: "v1", Harness: harness, Platforms: platforms, Files: files}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeDisk(t, dir, ".bonsai/assets.json", string(data))
}

// newPlatformTestSet builds an asset set spanning shared assets and all four
// platform directories.
func newPlatformTestSet(t *testing.T) (fstest.MapFS, []File, map[string]string) {
	t.Helper()
	content := map[string]string{
		".agents/skills/keep/SKILL.md": "keep v1\n",
		".claude/agents/worker.md":     "worker claude v1\n",
		".opencode/agents/worker.md":   "worker opencode v1\n",
		".codex/agents/worker.toml":    "name = \"worker\"\n",
		".zcode/agents/worker.md":      "worker zcode v1\n",
	}
	src := fstest.MapFS{}
	var files []File
	for path, data := range content {
		src[path] = &fstest.MapFile{Data: []byte(data)}
		files = append(files, File{Path: path, SHA256: sha256Hex([]byte(data))})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return src, files, content
}

func filePaths(files []File) []string {
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, f.Path)
	}
	return out
}

// installTestSet writes the current set to disk with a baseline matching it,
// so a test can vary just the piece it covers. Links are the caller's: a
// test asserting a still tree must establish them first.
func installTestSet(t *testing.T, dir string, files []File, content map[string]string, harnessSHA string) {
	t.Helper()
	for path, data := range content {
		writeDisk(t, dir, path, data)
	}
	writeBaseline(t, dir, "v1", harnessSHA, files)
}

// linkSkill creates .claude/skills/<name> as init would.
func linkSkill(t *testing.T, dir, name string) {
	t.Helper()
	dst := filepath.Join(dir, ".claude", "skills", name)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../.agents/skills/"+name, dst); err != nil {
		t.Fatal(err)
	}
}

// TestUpdateFileOutcomes covers the four file outcomes in one pass: keep is
// unmodified and overwritten, worker is locally modified and skipped, fresh
// is new and installed, the command file is retired, unmodified, deleted.
func TestUpdateFileOutcomes(t *testing.T) {
	dir := t.TempDir()
	src, files, _ := newTestSet(t)

	keepOld := "keep v1\n"
	base := []File{
		{Path: ".agents/skills/keep/SKILL.md", SHA256: sha256Hex([]byte(keepOld))},
		{Path: ".claude/agents/worker.md", SHA256: sha256Hex([]byte("worker v1\n"))},
		{Path: ".claude/commands/start.md", SHA256: sha256Hex([]byte("command v1\n"))},
	}
	writeDisk(t, dir, ".agents/skills/keep/SKILL.md", keepOld)
	writeDisk(t, dir, ".claude/agents/worker.md", "worker v1, locally edited\n")
	writeDisk(t, dir, ".claude/commands/start.md", "command v1\n")
	writeBaseline(t, dir, "v1", sha256Hex([]byte(oldHarness)), base)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+oldHarness)

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if got := readDisk(t, dir, ".agents/skills/keep/SKILL.md"); got != "keep v2\n" {
		t.Errorf("unmodified file = %q, want overwritten with the new version", got)
	}
	if got := readDisk(t, dir, ".claude/agents/worker.md"); got != "worker v1, locally edited\n" {
		t.Errorf("modified file = %q, want left untouched", got)
	}
	if got := readDisk(t, dir, ".agents/skills/fresh/SKILL.md"); got != "fresh v1\n" {
		t.Errorf("new asset = %q, want installed", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "commands", "start.md")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("retired unmodified file should be deleted, stat err = %v", err)
	}

	wantWritten := []string{".agents/skills/fresh/SKILL.md", ".agents/skills/keep/SKILL.md"}
	var written []string
	for _, f := range res.Files {
		written = append(written, f.Path)
	}
	if !reflect.DeepEqual(wantWritten, written) {
		t.Errorf("res.Files = %v, want %v", written, wantWritten)
	}
	if want := []string{".claude/commands/start.md"}; !reflect.DeepEqual(want, res.Removed) {
		t.Errorf("res.Removed = %v, want %v", res.Removed, want)
	}
	if want := []string{".claude/agents/worker.md"}; !reflect.DeepEqual(want, res.Conflicts) {
		t.Errorf("res.Conflicts = %v, want %v", res.Conflicts, want)
	}

	m := loadManifest(t, dir)
	if m.Version != "v2" || m.Harness != sha256Hex([]byte(newHarness)) {
		t.Errorf("baseline rewritten to %q/%q, want v2 and the new harness hash", m.Version, m.Harness)
	}
	if len(m.Files) != len(files) {
		t.Errorf("baseline lists %d files, want the %d of the new set", len(m.Files), len(files))
	}

	for _, name := range []string{"keep", "fresh"} {
		rel := ".claude/skills/" + name
		if want := "../../.agents/skills/" + name; readLink(t, dir, rel) != want {
			t.Errorf("%s -> %q, want %q", rel, readLink(t, dir, rel), want)
		}
	}
}

// TestUpdateSegmentOutcomes covers the three AGENTS.md outcomes — splice,
// conflict skip, append — plus a missing file.
func TestUpdateSegmentOutcomes(t *testing.T) {
	tests := []struct {
		name    string
		agents  string // "" means absent
		after   string
		action  string
		conflic bool
	}{
		{
			name:   "unmodified spliced",
			agents: "# Mine\r\n\r\n" + oldHarness,
			after:  "# Mine\r\n\r\n" + newHarness,
			action: "updated",
		},
		{
			name:    "modified skipped",
			agents:  "# Mine\n\n" + oldHarness + "local tweak\n",
			after:   "# Mine\n\n" + oldHarness + "local tweak\n",
			action:  "skipped",
			conflic: true,
		},
		{
			name:   "no marker appended",
			agents: "# Mine\nguide\n",
			after:  "# Mine\nguide\n\n" + newHarness,
			action: "appended",
		},
		{
			name:   "missing created",
			agents: "",
			after:  newHarness,
			action: "created",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			src, files, content := newTestSet(t)
			installTestSet(t, dir, files, content, sha256Hex([]byte(oldHarness)))
			if tt.agents != "" {
				writeDisk(t, dir, "AGENTS.md", tt.agents)
				if err := os.Chmod(filepath.Join(dir, "AGENTS.md"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			res, err := Update(dir, "v2", src, files, newHarness, false, nil)
			if err != nil {
				t.Fatalf("Update: %v", err)
			}
			if res.Agents != tt.action {
				t.Errorf("Agents = %q, want %q", res.Agents, tt.action)
			}
			if got := readDisk(t, dir, "AGENTS.md"); got != tt.after {
				t.Errorf("AGENTS.md =\n%q\nwant\n%q", got, tt.after)
			}
			if tt.agents != "" && runtime.GOOS != "windows" { // a pre-existing file keeps its mode (Windows has no Unix permission bits)
				if fi, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err != nil || fi.Mode().Perm() != 0o600 {
					t.Errorf("AGENTS.md mode = %v (%v), want 0600 kept", fi.Mode().Perm(), err)
				}
			}
			wantConflicts := 0
			if tt.conflic {
				wantConflicts = 1
			}
			if len(res.Conflicts) != wantConflicts {
				t.Errorf("Conflicts = %v, want %d entries", res.Conflicts, wantConflicts)
			}
		})
	}
}

// TestUpdateOldSchemaBaseline covers the safe default for a v1 baseline
// (no harness field): the segment cannot be proven unmodified, so it is
// skipped and reported — spliced only under --force.
func TestUpdateOldSchemaBaseline(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newTestSet(t)
	for path, data := range content {
		writeDisk(t, dir, path, data)
	}
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+oldHarness)
	// A v1 manifest: same shape without the harness field.
	type v1 struct {
		Version string `json:"version"`
		Files   []File `json:"files"`
	}
	data, err := json.MarshalIndent(v1{Version: "v0", Files: files}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeDisk(t, dir, ".bonsai/assets.json", string(data))

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if res.Agents != "skipped" || !reflect.DeepEqual(res.Conflicts, []string{"AGENTS.md"}) {
		t.Errorf("old schema: Agents = %q, Conflicts = %v; want skipped and AGENTS.md reported", res.Agents, res.Conflicts)
	}
	if got := readDisk(t, dir, "AGENTS.md"); got != "# Mine\n\n"+oldHarness {
		t.Errorf("old schema: AGENTS.md changed to %q, want untouched without --force", got)
	}

	res, err = Update(dir, "v2", src, files, newHarness, true, nil)
	if err != nil {
		t.Fatalf("Update --force: %v", err)
	}
	if res.Agents != "updated" || len(res.Conflicts) != 0 {
		t.Errorf("force: Agents = %q, Conflicts = %v; want updated and none", res.Agents, res.Conflicts)
	}
	if got := readDisk(t, dir, "AGENTS.md"); got != "# Mine\n\n"+newHarness {
		t.Errorf("force: AGENTS.md = %q, want spliced to the new harness", got)
	}
}

// TestUpdateForceOverwrites covers --force resolving every conflict kind:
// the modified file, the modified retired file, and the modified segment.
func TestUpdateForceOverwrites(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newTestSet(t)
	keepOld := "keep v1\n"
	base := []File{
		{Path: ".agents/skills/keep/SKILL.md", SHA256: sha256Hex([]byte(keepOld))},
		{Path: ".claude/agents/worker.md", SHA256: sha256Hex([]byte("worker v1\n"))},
		{Path: ".claude/commands/start.md", SHA256: sha256Hex([]byte("command v1\n"))},
	}
	writeDisk(t, dir, ".agents/skills/keep/SKILL.md", keepOld)
	writeDisk(t, dir, ".claude/agents/worker.md", "worker v1, locally edited\n")
	writeDisk(t, dir, ".claude/commands/start.md", "command v1, kept locally\n")
	writeBaseline(t, dir, "v1", sha256Hex([]byte(oldHarness)), base)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+oldHarness+"local tweak\n")

	res, err := Update(dir, "v2", src, files, newHarness, true, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none under --force", res.Conflicts)
	}
	if got := readDisk(t, dir, ".claude/agents/worker.md"); got != content[".claude/agents/worker.md"] {
		t.Errorf("modified file = %q, want the new version", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "commands", "start.md")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("modified retired file should be deleted under --force, stat err = %v", err)
	}
	if got := readDisk(t, dir, "AGENTS.md"); got != "# Mine\n\n"+newHarness {
		t.Errorf("AGENTS.md = %q, want spliced to the new harness", got)
	}
}

// TestUpdateRetiredModifiedKept covers the retire conflict: a retired file
// the user modified is kept and reported rather than deleted, stays reported
// on rerun (its baseline entry is carried in the manifest), and --force then
// removes it.
func TestUpdateRetiredModifiedKept(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newTestSet(t)
	retired := ".claude/commands/start.md"
	retiredOld := "command v1\n"
	base := append(append([]File{}, files...),
		File{Path: retired, SHA256: sha256Hex([]byte(retiredOld))})
	for path, data := range content {
		writeDisk(t, dir, path, data)
	}
	writeDisk(t, dir, retired, "command v1, kept locally\n")
	writeBaseline(t, dir, "v1", sha256Hex([]byte(newHarness)), base)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !reflect.DeepEqual(res.Conflicts, []string{retired}) {
		t.Errorf("Conflicts = %v, want [%s]", res.Conflicts, retired)
	}
	if len(res.Removed) != 0 || len(res.Files) != 0 {
		t.Errorf("Removed = %v, Files = %v; want both empty", res.Removed, res.Files)
	}
	if got := readDisk(t, dir, retired); got != "command v1, kept locally\n" {
		t.Errorf("retired modified file = %q, want it kept", got)
	}
	m := loadManifest(t, dir)
	if len(m.Files) != len(files)+1 {
		t.Fatalf("manifest lists %d files, want the new set plus the carried conflict", len(m.Files))
	}
	var carried *File
	for i := range m.Files {
		if m.Files[i].Path == retired {
			carried = &m.Files[i]
		}
	}
	if carried == nil || carried.SHA256 != sha256Hex([]byte(retiredOld)) {
		t.Errorf("carried retired entry = %+v, want the baseline file with sha %s", carried, sha256Hex([]byte(retiredOld)))
	}

	// A rerun keeps reporting the conflict; nothing is deleted without --force.
	res, err = Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("rerun Update: %v", err)
	}
	if !reflect.DeepEqual(res.Conflicts, []string{retired}) {
		t.Errorf("rerun Conflicts = %v, want [%s]", res.Conflicts, retired)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(retired))); err != nil {
		t.Errorf("retired modified file should still exist after rerun: %v", err)
	}

	res, err = Update(dir, "v2", src, files, newHarness, true, nil)
	if err != nil {
		t.Fatalf("Update --force: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("force Conflicts = %v, want none", res.Conflicts)
	}
	if !reflect.DeepEqual(res.Removed, []string{retired}) {
		t.Errorf("force Removed = %v, want [%s]", res.Removed, retired)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(retired))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("retired file should be deleted under --force, stat err = %v", err)
	}
	if m := loadManifest(t, dir); len(m.Files) != len(files) {
		t.Errorf("manifest after force lists %d files, want the new set only", len(m.Files))
	}
}

// TestUpdateDeletedBaselineFile covers the safe default for a managed file
// removed from disk: without --force it is reported as a conflict and not
// silently reinstalled, the conflict persists on rerun, and --force restores
// the file.
func TestUpdateDeletedBaselineFile(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newTestSet(t)
	installTestSet(t, dir, files, content, sha256Hex([]byte(newHarness)))
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
	gone := ".claude/agents/worker.md"
	if err := os.Remove(filepath.Join(dir, filepath.FromSlash(gone))); err != nil {
		t.Fatal(err)
	}

	for _, attempt := range []string{"first", "rerun"} {
		res, err := Update(dir, "v2", src, files, newHarness, false, nil)
		if err != nil {
			t.Fatalf("%s Update: %v", attempt, err)
		}
		if !reflect.DeepEqual(res.Conflicts, []string{gone}) {
			t.Errorf("%s Conflicts = %v, want [%s]", attempt, res.Conflicts, gone)
		}
		if len(res.Files) != 0 || len(res.Removed) != 0 {
			t.Errorf("%s wrote/removed files: Files = %v, Removed = %v", attempt, res.Files, res.Removed)
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(gone))); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: deleted file should stay absent, stat err = %v", attempt, err)
		}
	}

	res, err := Update(dir, "v2", src, files, newHarness, true, nil)
	if err != nil {
		t.Fatalf("Update --force: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("force Conflicts = %v, want none", res.Conflicts)
	}
	if len(res.Files) != 1 || res.Files[0].Path != gone {
		t.Errorf("force Files = %v, want [%s]", res.Files, gone)
	}
	if got := readDisk(t, dir, gone); got != content[gone] {
		t.Errorf("restored file = %q, want %q", got, content[gone])
	}
	if res, err := Update(dir, "v2", src, files, newHarness, false, nil); err != nil || len(res.Conflicts) != 0 {
		t.Errorf("update after force = %v (conflicts %v), want clean", err, res.Conflicts)
	}
}

// TestUpdateForeignUntouched covers what update never claims: files and
// links it did not install — including a user skill linked the bonsai way
// but absent from the baseline.
func TestUpdateForeignUntouched(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newTestSet(t)
	installTestSet(t, dir, files, content, sha256Hex([]byte(newHarness)))
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
	linkSkill(t, dir, "keep")
	linkSkill(t, dir, "fresh")
	writeDisk(t, dir, ".agents/skills/mine/SKILL.md", "mine\n")
	linkSkill(t, dir, "mine")
	if err := os.Symlink("/opt/skills/elsewhere", filepath.Join(dir, ".claude", "skills", "elsewhere")); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterHook(dir, PlatformClaude); err != nil {
		t.Fatal(err)
	}
	before := snapshotTree(t, dir)

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Conflicts) != 0 || len(res.Files) != 0 || len(res.Removed) != 0 {
		t.Errorf("clean tree: %+v, want no changes reported", res)
	}
	after := snapshotTree(t, dir)
	before["file:.bonsai/assets.json"], after["file:.bonsai/assets.json"] = "", ""
	if !reflect.DeepEqual(before, after) {
		t.Errorf("foreign files/links changed:\nbefore %v\nafter  %v", before, after)
	}
}

// TestUpdateRetiredLinkDeleted covers the retire side of the links: a skill
// in the baseline but not in the new set loses its file and its symlink.
func TestUpdateRetiredLinkDeleted(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newTestSet(t)
	oldSkill := ".agents/skills/old/SKILL.md"
	base := append(append([]File{}, files...),
		File{Path: oldSkill, SHA256: sha256Hex([]byte("old skill\n"))})
	for path, data := range content {
		writeDisk(t, dir, path, data)
	}
	writeDisk(t, dir, oldSkill, "old skill\n")
	writeBaseline(t, dir, "v1", sha256Hex([]byte(newHarness)), base)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
	linkSkill(t, dir, "old")

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dir, ".claude", "skills", "old")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("retired skill link should be deleted, lstat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents", "skills", "old", "SKILL.md")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("retired skill file should be deleted, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents", "skills", "old")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("emptied skill directory should be removed, stat err = %v", err)
	}
	for _, name := range []string{"keep", "fresh"} {
		rel := ".claude/skills/" + name
		if want := "../../.agents/skills/" + name; readLink(t, dir, rel) != want {
			t.Errorf("%s -> %q, want %q", rel, readLink(t, dir, rel), want)
		}
	}
	if !reflect.DeepEqual(res.Removed, []string{oldSkill}) {
		t.Errorf("res.Removed = %v, want [%s]", res.Removed, oldSkill)
	}
}

// TestUpdateCleanSync covers the no-op pass: baseline at the current set,
// disk matching it — nothing written, nothing removed, no conflicts, and
// only the manifest's version moving.
func TestUpdateCleanSync(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newTestSet(t)
	installTestSet(t, dir, files, content, sha256Hex([]byte(newHarness)))
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
	linkSkill(t, dir, "keep")
	linkSkill(t, dir, "fresh")
	if _, err := RegisterHook(dir, PlatformClaude); err != nil {
		t.Fatal(err)
	}
	before := snapshotTree(t, dir)

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Files) != 0 || len(res.Removed) != 0 || len(res.Conflicts) != 0 {
		t.Errorf("clean sync reported %+v, want only the manifest rewrite", res)
	}
	if res.Agents != "unchanged" {
		t.Errorf("Agents = %q, want unchanged", res.Agents)
	}
	if len(res.Links) != 2 {
		t.Errorf("%d links, want the 2 live skills", len(res.Links))
	}

	after := snapshotTree(t, dir)
	before["file:.bonsai/assets.json"], after["file:.bonsai/assets.json"] = "", ""
	if !reflect.DeepEqual(before, after) {
		t.Errorf("clean sync changed the tree:\nbefore %v\nafter  %v", before, after)
	}
	if m := loadManifest(t, dir); m.Version != "v2" {
		t.Errorf("manifest version = %q, want v2", m.Version)
	}
}

// TestUpdateAgentRename covers the upgrade across the subagent rename: an
// install whose baseline lists the two old agent files unmodified loses both
// as retired assets and gains bonsai-coder.md / bonsai-doc-reviewer.md /
// bonsai-reviewer.md from the real embedded set. The old baseline is the
// embedded baseline minus the renamed files and the later doc reviewer, plus
// the two old agent entries.
func TestUpdateAgentRename(t *testing.T) {
	isolateMCodeData(t)
	dir := t.TempDir()
	files, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	src := FS()
	harness := HarnessBlock()

	// Composed rather than spelled out: the retired names must not appear in
	// the embedded asset tree or its greps.
	oldAgentPath := func(name string) string { return ".claude/agents/bonsai-" + name + ".md" }
	oldAgents := []string{oldAgentPath("code"), oldAgentPath("check")}
	newAgents := map[string]bool{
		".claude/agents/bonsai-coder.md":        true,
		".claude/agents/bonsai-doc-reviewer.md": true,
		".claude/agents/bonsai-reviewer.md":     true,
	}

	var base []File
	for _, f := range files {
		if newAgents[f.Path] {
			continue
		}
		// The pre-rename baseline predates the rendered platform files.
		if p, ok := PlatformOf(f.Path); ok && p != PlatformClaude {
			continue
		}
		data, err := fs.ReadFile(src, f.Path)
		if err != nil {
			t.Fatal(err)
		}
		writeDisk(t, dir, f.Path, string(data))
		base = append(base, f)
	}
	for _, path := range oldAgents {
		data := "old agent " + path + "\n"
		writeDisk(t, dir, path, data)
		base = append(base, File{Path: path, SHA256: sha256Hex([]byte(data))})
	}
	writeBaseline(t, dir, "v1", sha256Hex([]byte(harness)), base)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+harness)

	res, err := Update(dir, "v2", src, files, harness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", res.Conflicts)
	}

	gotRemoved := append([]string{}, res.Removed...)
	sort.Strings(gotRemoved)
	wantRemoved := append([]string{}, oldAgents...)
	sort.Strings(wantRemoved)
	if !reflect.DeepEqual(gotRemoved, wantRemoved) {
		t.Errorf("Removed = %v, want %v", gotRemoved, wantRemoved)
	}
	for _, path := range wantRemoved {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path))); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("retired %s should be deleted, stat err = %v", path, err)
		}
	}

	var written []string
	for _, f := range res.Files {
		written = append(written, f.Path)
	}
	sort.Strings(written)
	wantWritten := []string{".claude/agents/bonsai-coder.md", ".claude/agents/bonsai-doc-reviewer.md", ".claude/agents/bonsai-reviewer.md"}
	if !reflect.DeepEqual(written, wantWritten) {
		t.Errorf("Files = %v, want %v", written, wantWritten)
	}
	for _, path := range wantWritten {
		want, err := fs.ReadFile(src, path)
		if err != nil {
			t.Fatal(err)
		}
		if got := readDisk(t, dir, path); got != string(want) {
			t.Errorf("%s = %q, want the embedded copy", path, got)
		}
	}
}

// TestUpdateNoBaseline covers the entry error: a fresh project is pointed
// at init, an installed one that lost its record at version control.
func TestUpdateNoBaseline(t *testing.T) {
	src, files, _ := newTestSet(t)
	t.Run("fresh dir", func(t *testing.T) {
		dir := t.TempDir()
		_, err := Update(dir, "v2", src, files, newHarness, false, nil)
		if err == nil || !strings.Contains(err.Error(), "bonsai init") {
			t.Errorf("fresh dir error = %v, want a pointer at bonsai init", err)
		}
	})

	t.Run("installed dir", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, ".bonsai", "tasks"), 0o755); err != nil {
			t.Fatal(err)
		}
		_, err := Update(dir, "v2", src, files, newHarness, false, nil)
		if err == nil || !strings.Contains(err.Error(), "version control") {
			t.Errorf("installed dir error = %v, want a pointer at version control", err)
		}
	})
}

// TestUpdateFollowsManifestPlatforms covers a no-flag update: the platforms
// recorded in the baseline stay in force, and files of unselected platforms
// are neither installed nor recorded.
func TestUpdateFollowsManifestPlatforms(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newPlatformTestSet(t)
	selected := FilterFiles(files, []Platform{PlatformOpenCode})
	for _, f := range selected {
		writeDisk(t, dir, f.Path, content[f.Path])
	}
	writePlatformBaseline(t, dir, sha256Hex([]byte(newHarness)), []string{"opencode"}, selected)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if want := []Platform{PlatformOpenCode}; !reflect.DeepEqual(res.Platforms, want) {
		t.Errorf("Platforms = %v, want %v", res.Platforms, want)
	}
	if len(res.Conflicts) != 0 || len(res.Removed) != 0 || len(res.Files) != 0 {
		t.Errorf("clean sync reported %+v, want no changes", res)
	}
	for _, rel := range []string{".claude", ".codex", ".zcode"} {
		if _, err := os.Lstat(filepath.Join(dir, rel)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s should not be installed, lstat err = %v", rel, err)
		}
	}
	if got := readDisk(t, dir, ".opencode/agents/worker.md"); got != content[".opencode/agents/worker.md"] {
		t.Errorf("opencode file = %q, want the embedded content", got)
	}
	m := loadManifest(t, dir)
	if got, want := m.Platforms, []string{"opencode"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}
	if got, want := filePaths(m.Files), filePaths(selected); !reflect.DeepEqual(got, want) {
		t.Errorf("manifest files = %v, want %v", got, want)
	}
}

// TestUpdatePlatformAddAndRemove covers changing platforms with the explicit
// list: adding one installs its files, removing one deletes its unmodified
// files, and the manifest tracks the effective selection.
func TestUpdatePlatformAddAndRemove(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newPlatformTestSet(t)
	selected := FilterFiles(files, []Platform{PlatformOpenCode})
	for _, f := range selected {
		writeDisk(t, dir, f.Path, content[f.Path])
	}
	writePlatformBaseline(t, dir, sha256Hex([]byte(newHarness)), []string{"opencode"}, selected)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)

	// Add codex.
	res, err := Update(dir, "v2", src, files, newHarness, false, []Platform{PlatformOpenCode, PlatformCodex})
	if err != nil {
		t.Fatalf("Update add: %v", err)
	}
	if want := []Platform{PlatformOpenCode, PlatformCodex}; !reflect.DeepEqual(res.Platforms, want) {
		t.Errorf("Platforms = %v, want %v", res.Platforms, want)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", res.Conflicts)
	}
	if got, want := filePaths(res.Files), []string{".codex/agents/worker.toml"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %v, want %v", got, want)
	}
	if got := readDisk(t, dir, ".codex/agents/worker.toml"); got != content[".codex/agents/worker.toml"] {
		t.Errorf("codex file = %q, want the embedded content", got)
	}
	m := loadManifest(t, dir)
	wantFiles := FilterFiles(files, []Platform{PlatformOpenCode, PlatformCodex})
	if got, want := filePaths(m.Files), filePaths(wantFiles); !reflect.DeepEqual(got, want) {
		t.Errorf("manifest files = %v, want %v", got, want)
	}
	if got, want := m.Platforms, []string{"opencode", "codex"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}

	// Drop opencode, keep codex.
	res, err = Update(dir, "v3", src, files, newHarness, false, []Platform{PlatformCodex})
	if err != nil {
		t.Fatalf("Update remove: %v", err)
	}
	if want := []Platform{PlatformCodex}; !reflect.DeepEqual(res.Platforms, want) {
		t.Errorf("Platforms = %v, want %v", res.Platforms, want)
	}
	if want := []string{".opencode/agents/worker.md"}; !reflect.DeepEqual(res.Removed, want) {
		t.Errorf("Removed = %v, want %v", res.Removed, want)
	}
	if _, err := os.Stat(filepath.Join(dir, ".opencode", "agents", "worker.md")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unmodified opencode file should be deleted, stat err = %v", err)
	}
	m = loadManifest(t, dir)
	wantFiles = FilterFiles(files, []Platform{PlatformCodex})
	if got, want := filePaths(m.Files), filePaths(wantFiles); !reflect.DeepEqual(got, want) {
		t.Errorf("manifest files = %v, want %v", got, want)
	}
	if got, want := m.Platforms, []string{"codex"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}
}

// TestUpdateRemoveClaudeCleansLinks covers dropping claude: bonsai skill
// links disappear, CLAUDE.md is unlinked, and user files, directories, and
// other-target links survive.
func TestUpdateRemoveClaudeCleansLinks(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newPlatformTestSet(t)
	selected := FilterFiles(files, []Platform{PlatformClaude, PlatformOpenCode})
	for _, f := range selected {
		writeDisk(t, dir, f.Path, content[f.Path])
	}
	writePlatformBaseline(t, dir, sha256Hex([]byte(newHarness)), []string{"claude", "opencode"}, selected)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
	linkSkill(t, dir, "keep")
	linkSkill(t, dir, "extra") // bonsai-shaped link outside the baseline
	writeDisk(t, dir, ".claude/skills/mine.txt", "mine\n")
	writeDisk(t, dir, ".claude/skills/userdir/note.md", "note\n")
	if err := os.Symlink("/opt/skills/elsewhere", filepath.Join(dir, ".claude", "skills", "elsewhere")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("AGENTS.md", filepath.Join(dir, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}

	res, err := Update(dir, "v2", src, files, newHarness, false, []Platform{PlatformOpenCode})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Links) != 0 {
		t.Errorf("Links = %v, want none without claude", res.Links)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", res.Conflicts)
	}
	if want := []string{".claude/agents/worker.md"}; !reflect.DeepEqual(res.Removed, want) {
		t.Errorf("Removed = %v, want %v", res.Removed, want)
	}
	for _, gone := range []string{".claude/skills/keep", ".claude/skills/extra", "CLAUDE.md"} {
		if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(gone))); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s should be removed, lstat err = %v", gone, err)
		}
	}
	for _, kept := range []string{".claude/skills/mine.txt", ".claude/skills/userdir/note.md"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(kept))); err != nil {
			t.Errorf("%s should be kept: %v", kept, err)
		}
	}
	if got := readLink(t, dir, ".claude/skills/elsewhere"); got != "/opt/skills/elsewhere" {
		t.Errorf("foreign skill link -> %q, want /opt/skills/elsewhere", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "agents")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf(".claude/agents should be gone, stat err = %v", err)
	}
	m := loadManifest(t, dir)
	if got, want := m.Platforms, []string{"opencode"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}
	wantFiles := FilterFiles(files, []Platform{PlatformOpenCode})
	if got, want := filePaths(m.Files), filePaths(wantFiles); !reflect.DeepEqual(got, want) {
		t.Errorf("manifest files = %v, want %v", got, want)
	}
}

// TestUpdateRemoveClaudeDirWhenEmpty covers the empty-tree cleanup: when
// .claude holds only bonsai links and agent files, removing claude removes
// the directory itself.
func TestUpdateRemoveClaudeDirWhenEmpty(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newPlatformTestSet(t)
	selected := FilterFiles(files, []Platform{PlatformClaude})
	for _, f := range selected {
		writeDisk(t, dir, f.Path, content[f.Path])
	}
	writePlatformBaseline(t, dir, sha256Hex([]byte(newHarness)), []string{"claude"}, selected)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
	linkSkill(t, dir, "keep")
	if err := os.Symlink("AGENTS.md", filepath.Join(dir, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}

	res, err := Update(dir, "v2", src, files, newHarness, false, []Platform{PlatformZCode})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if want := []Platform{PlatformZCode}; !reflect.DeepEqual(res.Platforms, want) {
		t.Errorf("Platforms = %v, want %v", res.Platforms, want)
	}
	if _, err := os.Lstat(filepath.Join(dir, ".claude")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf(".claude should be removed when empty, lstat err = %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dir, "CLAUDE.md")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("CLAUDE.md should be removed, lstat err = %v", err)
	}
	if got := readDisk(t, dir, ".zcode/agents/worker.md"); got != content[".zcode/agents/worker.md"] {
		t.Errorf("zcode file = %q, want the embedded content", got)
	}
}

// TestUpdateRemoveClaudeKeepsForeignCLAUDE covers the two CLAUDE.md forms
// cleanup leaves alone: a regular file and a symlink pointing elsewhere.
func TestUpdateRemoveClaudeKeepsForeignCLAUDE(t *testing.T) {
	for _, tt := range []struct {
		name  string
		setup func(t *testing.T, path string)
	}{
		{"regular file", func(t *testing.T, path string) {
			if err := os.WriteFile(path, []byte("custom\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"symlink elsewhere", func(t *testing.T, path string) {
			if err := os.Symlink("docs/AGENT.md", path); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			src, files, content := newPlatformTestSet(t)
			selected := FilterFiles(files, []Platform{PlatformClaude, PlatformOpenCode})
			for _, f := range selected {
				writeDisk(t, dir, f.Path, content[f.Path])
			}
			writePlatformBaseline(t, dir, sha256Hex([]byte(newHarness)), []string{"claude", "opencode"}, selected)
			writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
			tt.setup(t, filepath.Join(dir, "CLAUDE.md"))

			if _, err := Update(dir, "v2", src, files, newHarness, false, []Platform{PlatformOpenCode}); err != nil {
				t.Fatalf("Update: %v", err)
			}
			if _, err := os.Lstat(filepath.Join(dir, "CLAUDE.md")); err != nil {
				t.Errorf("CLAUDE.md should be kept: %v", err)
			}
		})
	}
}

// TestUpdateOldManifestSyncsClaudeOnly covers the baseline written before
// platforms existed: it means claude, so only claude and shared assets sync.
func TestUpdateOldManifestSyncsClaudeOnly(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newPlatformTestSet(t)
	selected := FilterFiles(files, []Platform{PlatformClaude})
	for _, f := range selected {
		writeDisk(t, dir, f.Path, content[f.Path])
	}
	writeBaseline(t, dir, "v1", sha256Hex([]byte(newHarness)), selected)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)

	res, err := Update(dir, "v2", src, files, newHarness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if want := []Platform{PlatformClaude}; !reflect.DeepEqual(res.Platforms, want) {
		t.Errorf("Platforms = %v, want %v", res.Platforms, want)
	}
	for _, rel := range []string{".opencode", ".codex", ".zcode"} {
		if _, err := os.Lstat(filepath.Join(dir, rel)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s should not be installed, lstat err = %v", rel, err)
		}
	}
	if got := readLink(t, dir, ".claude/skills/keep"); got != "../../.agents/skills/keep" {
		t.Errorf(".claude/skills/keep -> %q, want the bonsai skill link", got)
	}
	m := loadManifest(t, dir)
	if got, want := m.Platforms, []string{"claude"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}
	if got, want := filePaths(m.Files), filePaths(selected); !reflect.DeepEqual(got, want) {
		t.Errorf("manifest files = %v, want %v", got, want)
	}
}

// TestUpdateRemovePlatformModifiedConflict covers the retire conflict across
// platforms: removing a platform whose file was edited keeps the file, reports
// the conflict, and carries its baseline entry.
func TestUpdateRemovePlatformModifiedConflict(t *testing.T) {
	dir := t.TempDir()
	src, files, content := newPlatformTestSet(t)
	selected := FilterFiles(files, []Platform{PlatformOpenCode, PlatformCodex})
	for _, f := range selected {
		writeDisk(t, dir, f.Path, content[f.Path])
	}
	writePlatformBaseline(t, dir, sha256Hex([]byte(newHarness)), []string{"opencode", "codex"}, selected)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+newHarness)
	const edited = "name = \"worker\" # local edit\n"
	writeDisk(t, dir, ".codex/agents/worker.toml", edited)

	res, err := Update(dir, "v2", src, files, newHarness, false, []Platform{PlatformOpenCode})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if want := []string{".codex/agents/worker.toml"}; !reflect.DeepEqual(res.Conflicts, want) {
		t.Errorf("Conflicts = %v, want %v", res.Conflicts, want)
	}
	if len(res.Removed) != 0 {
		t.Errorf("Removed = %v, want none", res.Removed)
	}
	if got := readDisk(t, dir, ".codex/agents/worker.toml"); got != edited {
		t.Errorf("modified file = %q, want it kept", got)
	}
	m := loadManifest(t, dir)
	if got, want := m.Platforms, []string{"opencode"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}
	wantFiles := append(filePaths(FilterFiles(files, []Platform{PlatformOpenCode})), ".codex/agents/worker.toml")
	if got := filePaths(m.Files); !reflect.DeepEqual(got, wantFiles) {
		t.Errorf("manifest files = %v, want %v", got, wantFiles)
	}

	res, err = Update(dir, "v3", src, files, newHarness, false, []Platform{PlatformOpenCode})
	if err != nil {
		t.Fatalf("rerun Update: %v", err)
	}
	if want := []string{".codex/agents/worker.toml"}; !reflect.DeepEqual(res.Conflicts, want) {
		t.Errorf("rerun Conflicts = %v, want %v", res.Conflicts, want)
	}
}

// writePreLicenseBaseline lays down an install from before the license
// notices shipped, built from the embedded set: every file outside .bonsai/
// is on disk and in the manifest, and AGENTS.md carries the harness block.
// The manifest records every platform — without a platforms list update
// reads the install as Claude-only and retires the other platforms' agent
// files, which this baseline does have on disk. MCode agents go to the
// resolved user-level data directory (assetPath), so callers isolate
// MINIMAX_DATA_DIR with isolateMCodeData first.
func writePreLicenseBaseline(t *testing.T, dir string) {
	t.Helper()
	files, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	var base []File
	for _, f := range files {
		if strings.HasPrefix(f.Path, ".bonsai/") {
			continue
		}
		data, err := fs.ReadFile(FS(), f.Path)
		if err != nil {
			t.Fatal(err)
		}
		dst, err := assetPath(dir, f.Path)
		if err != nil {
			t.Fatal(err)
		}
		writeDiskAt(t, dst, string(data))
		base = append(base, f)
	}
	writePlatformBaseline(t, dir, sha256Hex([]byte(HarnessBlock())), platformNames(AllPlatforms), base)
	writeDisk(t, dir, "AGENTS.md", "# Mine\n\n"+HarnessBlock())
}

// TestUpdateInstallsLicenseNotices covers the upgrade that first ships the
// license notices: an install from before them gains .bonsai/LICENSE and
// .bonsai/THIRD_PARTY_LICENSES.md and nothing else moves — no conflicts, no
// retirements, every recorded platform still in force.
func TestUpdateInstallsLicenseNotices(t *testing.T) {
	isolateMCodeData(t)
	dir := t.TempDir()
	writePreLicenseBaseline(t, dir)
	files, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	harness := HarnessBlock()

	res, err := Update(dir, "v2", FS(), files, harness, false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !reflect.DeepEqual(res.Platforms, AllPlatforms) {
		t.Errorf("Platforms = %v, want %v", res.Platforms, AllPlatforms)
	}
	if len(res.Conflicts) != 0 || len(res.Removed) != 0 {
		t.Errorf("Conflicts = %v, Removed = %v; want neither", res.Conflicts, res.Removed)
	}
	want := []string{".bonsai/LICENSE", ".bonsai/THIRD_PARTY_LICENSES.md"}
	if got := filePaths(res.Files); !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %v, want %v", got, want)
	}
	for _, path := range want {
		embedded, err := fs.ReadFile(FS(), path)
		if err != nil {
			t.Fatal(err)
		}
		if got := readDisk(t, dir, path); got != string(embedded) {
			t.Errorf("%s = %q, want the embedded copy", path, got)
		}
	}
	if got, want := filePaths(loadManifest(t, dir).Files), filePaths(files); !reflect.DeepEqual(got, want) {
		t.Errorf("manifest files = %v, want %v", got, want)
	}
}

// TestUpdateKeepsForeignLicenseFile covers a file the user already keeps at
// .bonsai/LICENSE, absent from the baseline: not provably bonsai's to
// overwrite, so update reports the conflict and leaves it alone — while the
// notice at the other new path, which nothing occupies, is installed.
func TestUpdateKeepsForeignLicenseFile(t *testing.T) {
	isolateMCodeData(t)
	dir := t.TempDir()
	writePreLicenseBaseline(t, dir)
	const foreign = "Proprietary. All rights reserved.\n"
	writeDisk(t, dir, ".bonsai/LICENSE", foreign)
	files, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}

	res, err := Update(dir, "v2", FS(), files, HarnessBlock(), false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if want := []string{".bonsai/LICENSE"}; !reflect.DeepEqual(res.Conflicts, want) {
		t.Errorf("Conflicts = %v, want %v", res.Conflicts, want)
	}
	if got := readDisk(t, dir, ".bonsai/LICENSE"); got != foreign {
		t.Errorf("foreign .bonsai/LICENSE = %q, want it untouched", got)
	}
	embedded, err := fs.ReadFile(FS(), ".bonsai/THIRD_PARTY_LICENSES.md")
	if err != nil {
		t.Fatal(err)
	}
	if got := readDisk(t, dir, ".bonsai/THIRD_PARTY_LICENSES.md"); got != string(embedded) {
		t.Errorf(".bonsai/THIRD_PARTY_LICENSES.md = %q, want the embedded copy", got)
	}
}
