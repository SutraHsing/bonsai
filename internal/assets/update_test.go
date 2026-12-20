package assets

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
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
	dst := filepath.Join(dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte(content), 0o644); err != nil {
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

	res, err := Update(dir, "v2", src, files, newHarness, false)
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

			res, err := Update(dir, "v2", src, files, newHarness, false)
			if err != nil {
				t.Fatalf("Update: %v", err)
			}
			if res.Agents != tt.action {
				t.Errorf("Agents = %q, want %q", res.Agents, tt.action)
			}
			if got := readDisk(t, dir, "AGENTS.md"); got != tt.after {
				t.Errorf("AGENTS.md =\n%q\nwant\n%q", got, tt.after)
			}
			if tt.agents != "" { // a pre-existing file keeps its mode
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

	res, err := Update(dir, "v2", src, files, newHarness, false)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if res.Agents != "skipped" || !reflect.DeepEqual(res.Conflicts, []string{"AGENTS.md"}) {
		t.Errorf("old schema: Agents = %q, Conflicts = %v; want skipped and AGENTS.md reported", res.Agents, res.Conflicts)
	}
	if got := readDisk(t, dir, "AGENTS.md"); got != "# Mine\n\n"+oldHarness {
		t.Errorf("old schema: AGENTS.md changed to %q, want untouched without --force", got)
	}

	res, err = Update(dir, "v2", src, files, newHarness, true)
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

	res, err := Update(dir, "v2", src, files, newHarness, true)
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

	res, err := Update(dir, "v2", src, files, newHarness, false)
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
	res, err = Update(dir, "v2", src, files, newHarness, false)
	if err != nil {
		t.Fatalf("rerun Update: %v", err)
	}
	if !reflect.DeepEqual(res.Conflicts, []string{retired}) {
		t.Errorf("rerun Conflicts = %v, want [%s]", res.Conflicts, retired)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(retired))); err != nil {
		t.Errorf("retired modified file should still exist after rerun: %v", err)
	}

	res, err = Update(dir, "v2", src, files, newHarness, true)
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
		res, err := Update(dir, "v2", src, files, newHarness, false)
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

	res, err := Update(dir, "v2", src, files, newHarness, true)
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
	if res, err := Update(dir, "v2", src, files, newHarness, false); err != nil || len(res.Conflicts) != 0 {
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
	before := snapshotTree(t, dir)

	res, err := Update(dir, "v2", src, files, newHarness, false)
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

	res, err := Update(dir, "v2", src, files, newHarness, false)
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
	before := snapshotTree(t, dir)

	res, err := Update(dir, "v2", src, files, newHarness, false)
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
// as retired assets and gains bonsai-implementer.md / bonsai-reviewer.md from
// the real embedded set. The old baseline is the embedded baseline minus the
// renamed files, plus the two old agent entries.
func TestUpdateAgentRename(t *testing.T) {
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
		".claude/agents/bonsai-implementer.md": true,
		".claude/agents/bonsai-reviewer.md":    true,
	}

	var base []File
	for _, f := range files {
		if newAgents[f.Path] {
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

	res, err := Update(dir, "v2", src, files, harness, false)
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
	wantWritten := []string{".claude/agents/bonsai-implementer.md", ".claude/agents/bonsai-reviewer.md"}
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
		_, err := Update(dir, "v2", src, files, newHarness, false)
		if err == nil || !strings.Contains(err.Error(), "bonsai init") {
			t.Errorf("fresh dir error = %v, want a pointer at bonsai init", err)
		}
	})

	t.Run("installed dir", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, ".bonsai", "tasks"), 0o755); err != nil {
			t.Fatal(err)
		}
		_, err := Update(dir, "v2", src, files, newHarness, false)
		if err == nil || !strings.Contains(err.Error(), "version control") {
			t.Errorf("installed dir error = %v, want a pointer at version control", err)
		}
	})
}
