package panel

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/SutraHsing/bonsai/internal/task"
)

// The snapshot over a real .bonsai tree: the JSON contract's shape, the
// staleness rules, and the read-only guarantee — after every stale-record
// scenario the record is still there, and a snapshot leaves the tree as it
// found it.

// writeProject writes files into a fresh project directory, with directories
// made as needed, and returns its root.
func writeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		file := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// bonsaiTree lists the paths under a project's .bonsai, in a stable order —
// the tree a snapshot must leave as it found it.
func bonsaiTree(t *testing.T, root string) []string {
	t.Helper()
	var paths []string
	bonsai := filepath.Join(root, ".bonsai")
	err := filepath.WalkDir(bonsai, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(bonsai, path)
		if err != nil {
			return err
		}
		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(paths)
	return paths
}

// decodeSnapshot decodes a snapshot's JSON into maps, so the test reads what
// the panels read: the keys, and empty arrays as arrays.
func decodeSnapshot(t *testing.T, s *Snapshot) map[string]any {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestSnapshotKeysAndEmptyArrays(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json":               `{"status":"coding","title":"Demo","base":"96acf92c0d2b5b6e0d8d3b3a9d4c6e7f8091a2b3","branch":"zcode-extension","worktree":"../bonsai-worktrees/demo"}`,
		".bonsai/tasks/demo/prd.md":                  "# Demo\n",
		".bonsai/tasks/demo/design.md":               "# Design\n",
		".bonsai/tasks/solo/task.json":               `{"status":"planning","title":"Solo"}`,
		".bonsai/.runtime/sessions/zcode-s1.json":    `{"task":"demo"}`,
		".bonsai/.runtime/sessions/claude-s2.json":   `{"task":"demo"}`,
		".bonsai/.runtime/sessions/opencode-s3.json": `{"task":"demo"}`,
		".bonsai/.runtime/sessions/opencode-s4.json": `{"task":"demo"}`,
	})
	s := snapshot(root, "s1")
	m := decodeSnapshot(t, s)

	for _, key := range []string{"directory", "sessionID", "project", "binding", "task", "tasks"} {
		if _, has := m[key]; !has {
			t.Errorf("snapshot is missing %s", key)
		}
	}
	if m["directory"] != root || m["sessionID"] != "s1" || m["project"] != true {
		t.Errorf("top-level fields = %v", m)
	}

	// The bound task object carries every key the design names.
	task := m["task"].(map[string]any)
	for _, key := range []string{"dir", "title", "status", "statusKnown", "skill", "stages", "base", "baseShort", "branch", "worktree", "worktreePath", "finishedAt", "artifacts"} {
		if _, has := task[key]; !has {
			t.Errorf("task is missing %s", key)
		}
	}
	if task["dir"] != "demo" || task["status"] != "coding" || task["statusKnown"] != true {
		t.Errorf("task fields = %v", task)
	}
	if task["skill"] != "bonsai-code" {
		t.Errorf("skill = %v, want bonsai-code", task["skill"])
	}
	if task["baseShort"] != "96acf92" {
		t.Errorf("baseShort = %v, want 96acf92", task["baseShort"])
	}
	// worktree is "../bonsai-worktrees/demo": the .. pops the root's own name.
	if want := filepath.Clean(filepath.Join(root, "..", "bonsai-worktrees", "demo")); task["worktreePath"] != want {
		t.Errorf("worktreePath = %v, want %s", task["worktreePath"], want)
	}
	stages := task["stages"].([]any)
	if len(stages) != 5 {
		t.Fatalf("stages = %d entries, want 5", len(stages))
	}
	for i, want := range []string{"passed", "current", "future", "future", "future"} {
		if stages[i].(map[string]any)["state"] != want {
			t.Errorf("stage %d = %v, want %s", i, stages[i], want)
		}
	}
	artifacts := task["artifacts"].([]any)
	if len(artifacts) != 2 {
		t.Fatalf("artifacts = %d entries, want 2", len(artifacts))
	}
	if artifacts[0].(map[string]any)["name"] != "prd.md" || artifacts[1].(map[string]any)["name"] != "design.md" {
		t.Errorf("artifacts = %v, want prd.md then design.md", artifacts)
	}
	if artifacts[0].(map[string]any)["path"] != ".bonsai/tasks/demo/prd.md" {
		t.Errorf("artifact path = %v", artifacts[0])
	}

	// tasks lists the unfinished only, with the platforms grouped, ordered,
	// and marked.
	tasks := m["tasks"].([]any)
	if len(tasks) != 2 {
		t.Fatalf("tasks = %d entries, want 2", len(tasks))
	}
	for _, entry := range tasks {
		for _, key := range []string{"dir", "title", "status", "bound", "platforms"} {
			if _, has := entry.(map[string]any)[key]; !has {
				t.Errorf("task item is missing %s", key)
			}
		}
	}
	first := tasks[0].(map[string]any)
	if first["dir"] != "demo" || first["bound"] != true {
		t.Errorf("first task = %v, want demo bound", first)
	}
	groups := first["platforms"].([]any)
	var gotOrder []string
	for _, g := range groups {
		gotOrder = append(gotOrder, g.(map[string]any)["platform"].(string))
	}
	if !reflect.DeepEqual(gotOrder, []string{"claude", "opencode", "zcode"}) {
		t.Errorf("platform order = %v, want claude, opencode, zcode", gotOrder)
	}
	// The opencode group holds both sessions, id-sorted, none of them current:
	// the current session s1 is the zcode record.
	var opencode, zcode map[string]any
	for _, g := range groups {
		switch g.(map[string]any)["platform"] {
		case "opencode":
			opencode = g.(map[string]any)
		case "zcode":
			zcode = g.(map[string]any)
		}
	}
	sessions := opencode["sessions"].([]any)
	if len(sessions) != 2 {
		t.Fatalf("opencode sessions = %d, want 2", len(sessions))
	}
	if sessions[0].(map[string]any)["id"] != "s3" || sessions[0].(map[string]any)["current"] != false {
		t.Errorf("first opencode session = %v, want s3 not current", sessions[0])
	}
	if sessions[1].(map[string]any)["id"] != "s4" || sessions[1].(map[string]any)["current"] != false {
		t.Errorf("second opencode session = %v, want s4 not current", sessions[1])
	}
	zSessions := zcode["sessions"].([]any)
	if len(zSessions) != 1 || zSessions[0].(map[string]any)["id"] != "s1" || zSessions[0].(map[string]any)["current"] != true {
		t.Errorf("zcode sessions = %v, want s1 current", zSessions)
	}

	// A task nobody is bound to lists with an empty platforms array, not null.
	solo := tasks[1].(map[string]any)
	if solo["dir"] != "solo" || solo["bound"] != false {
		t.Errorf("second task = %v, want solo unbound", solo)
	}
	if _, ok := solo["platforms"].([]any); !ok {
		t.Errorf("solo platforms = %T, want an empty array", solo["platforms"])
	}
}

func TestSnapshotNoProject(t *testing.T) {
	root := t.TempDir()
	s := snapshot(root, "s1")
	m := decodeSnapshot(t, s)
	if m["project"] != false || m["binding"] != nil || m["task"] != nil {
		t.Errorf("no-project snapshot = %v", m)
	}
	if _, ok := m["tasks"].([]any); !ok {
		t.Errorf("tasks = %T, want an empty array", m["tasks"])
	}
	if !filepath.IsAbs(m["directory"].(string)) {
		t.Errorf("directory = %v, want absolute", m["directory"])
	}
}

func TestSnapshotUnboundAndStale(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json":            `{"status":"coding","title":"Demo"}`,
		".bonsai/.runtime/sessions/zcode-s1.json": `{"task":"gone"}`, // names a missing task
		".bonsai/.runtime/sessions/zcode-s2.json": "{not json",       // broken
		".bonsai/.runtime/sessions/zcode-s3.json": `{"task":"demo"}`, // s3's binding
	})
	s := snapshot(root, "s1")
	if s.Binding != nil || s.Task != nil {
		t.Errorf("a session with a stale record should be unbound: %+v", s.Binding)
	}
	if len(s.Tasks) != 1 || s.Tasks[0].Dir != "demo" {
		t.Errorf("tasks = %+v, want demo listed", s.Tasks)
	}

	// s3 is bound; every other record still stands, and so does s3's.
	for _, name := range []string{"zcode-s1.json", "zcode-s2.json", "zcode-s3.json"} {
		if _, err := os.Stat(filepath.Join(root, ".bonsai", ".runtime", "sessions", name)); err != nil {
			t.Errorf("record %s should still be there: %v", name, err)
		}
	}
}

func TestSnapshotStaleRecordsKept(t *testing.T) {
	scenarios := []struct {
		why    string
		record string
	}{
		{"names a missing task", `{"task":"gone"}`},
		{"names the archive", `{"task":"archive"}`},
		{"names a task outside", `{"task":"../demo"}`},
		{"names a corrupted task", `{"task":"broken"}`},
		{"names a finished task", `{"task":"done"}`},
		{"is not a record", "{not json"},
		{"is not JSON at all", "plain text"},
	}
	for _, sc := range scenarios {
		t.Run(sc.why, func(t *testing.T) {
			root := writeProject(t, map[string]string{
				".bonsai/tasks/demo/task.json":            `{"status":"coding","title":"Demo"}`,
				".bonsai/tasks/broken/task.json":          `{no`,
				".bonsai/tasks/done/task.json":            `{"status":"finished","finishedAt":"2026-12-29T00:00:00Z"}`,
				".bonsai/.runtime/sessions/zcode-s1.json": sc.record,
			})
			s := snapshot(root, "s1")
			if s.Binding != nil {
				t.Errorf("binding = %+v, want none", s.Binding)
			}
			if _, err := os.Stat(filepath.Join(root, ".bonsai", ".runtime", "sessions", "zcode-s1.json")); err != nil {
				t.Errorf("the stale record should still be on disk: %v", err)
			}
		})
	}
}

func TestSnapshotLeavesTheTreeUnchanged(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json":             `{"status":"coding","title":"Demo"}`,
		".bonsai/tasks/demo/prd.md":                "# Demo\n",
		".bonsai/tasks/gone/task.json":             `{"status":"reviewing"}`,
		".bonsai/tasks/broken/task.json":           `{no`,
		".bonsai/.runtime/sessions/zcode-s1.json":  `{"task":"gone"}`,
		".bonsai/.runtime/sessions/zcode-s2.json":  "{not json",
		".bonsai/.runtime/sessions/zcode-s3.json":  `{"task":"demo"}`,
		".bonsai/.runtime/sessions/claude-s3.json": `{"task":"demo"}`,
		".bonsai/.runtime/sessions/notes.txt":      "not a record",
	})
	before := bonsaiTree(t, root)
	snapshot(root, "s3")
	snapshot(root, "nobody")
	after := bonsaiTree(t, root)
	if !slices.Equal(before, after) {
		t.Errorf("the tree changed:\nbefore %v\nafter  %v", before, after)
	}
}

func TestSnapshotSkipsCorruptedAndMissingTasksDir(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json":      `{"status":"coding","title":"Demo"}`,
		".bonsai/tasks/broken/task.json":    `{"status": 5}`,
		".bonsai/tasks/archive/x/task.json": `{"status":"planning"}`,
	})
	s := snapshot(root, "")
	if len(s.Tasks) != 1 || s.Tasks[0].Dir != "demo" {
		t.Errorf("tasks = %+v, want demo only: broken skipped, archive ignored", s.Tasks)
	}

	// No tasks directory at all: no tasks, project still true.
	empty := writeProject(t, map[string]string{".bonsai/assets.json": "{}\n"})
	s = snapshot(empty, "")
	if !s.Project {
		t.Error("a .bonsai without tasks is still a project")
	}
	if len(s.Tasks) != 0 {
		t.Errorf("tasks = %+v, want none", s.Tasks)
	}
}

func TestSnapshotUnknownStatus(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json":            `{"status":"weird","title":"Demo"}`,
		".bonsai/.runtime/sessions/zcode-s1.json": `{"task":"demo"}`,
	})
	s := snapshot(root, "s1")
	if s.Task == nil || s.Task.StatusKnown {
		t.Fatalf("task = %+v, want an unknown status", s.Task)
	}
	if s.Task.Skill != "" {
		t.Errorf("skill = %q, want none for an unknown status", s.Task.Skill)
	}
	if s.Task.Stages != nil {
		t.Errorf("stages = %+v, want null", s.Task.Stages)
	}
	m := decodeSnapshot(t, s)
	taskJSON := m["task"].(map[string]any)
	if _, has := taskJSON["stages"]; !has {
		t.Error("stages must be present as null, not missing")
	}
	if taskJSON["stages"] != nil {
		t.Errorf("stages = %v, want null", taskJSON["stages"])
	}
}

// The skill the snapshot names is the one the session hook's line names: both
// read internal/task's one table, for every status a session may be bound in.
func TestSnapshotSkillIsPhaseSkill(t *testing.T) {
	for _, status := range stages[:4] {
		root := writeProject(t, map[string]string{
			".bonsai/tasks/demo/task.json":            fmt.Sprintf(`{"status":%q}`, status),
			".bonsai/.runtime/sessions/zcode-s1.json": `{"task":"demo"}`,
		})
		s := snapshot(root, "s1")
		want, ok := task.PhaseSkill(status)
		if !ok || s.Task == nil || s.Task.Skill != want {
			got := "<no bound task>"
			if s.Task != nil {
				got = s.Task.Skill
			}
			t.Errorf("status %q: skill = %q, want %q, the table's", status, got, want)
		}
	}
	if _, ok := task.PhaseSkill("weird"); ok {
		t.Error("an unknown status has a phase skill")
	}
}

func TestSnapshotFinishedTaskNotListed(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json":            `{"status":"coding","title":"Demo"}`,
		".bonsai/tasks/done/task.json":            `{"status":"finished","finishedAt":"2026-12-29T00:00:00Z"}`,
		".bonsai/.runtime/sessions/zcode-s1.json": `{"task":"done"}`,
	})
	s := snapshot(root, "s1")
	if s.Binding != nil {
		t.Errorf("binding = %+v, want none: finished tasks bind nobody", s.Binding)
	}
	for _, item := range s.Tasks {
		if item.Dir == "done" {
			t.Errorf("finished task listed: %+v", item)
		}
	}
}

// A directory under sessions/ that carries a record's name is not a record:
// the grouping offers regular files only, and a session whose only record
// would be that directory is bound to nothing.
func TestSnapshotIgnoresRecordNamedDirectory(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json":                 `{"status":"coding","title":"Demo"}`,
		".bonsai/.runtime/sessions/zcode-s1.json":      `{"task":"demo"}`,
		".bonsai/.runtime/sessions/zcode-s9.json/keep": "",
	})
	if s := snapshot(root, "s9"); s.Binding != nil {
		t.Errorf("a directory named like a record bound s9: %+v", s.Binding)
	}
	s := snapshot(root, "s1")
	if len(s.Tasks) != 1 || len(s.Tasks[0].Platforms) != 1 || s.Tasks[0].Platforms[0].Platform != "zcode" {
		t.Fatalf("tasks = %+v, want demo with one zcode group", s.Tasks)
	}
	if sessions := s.Tasks[0].Platforms[0].Sessions; len(sessions) != 1 || sessions[0].ID != "s1" {
		t.Errorf("zcode sessions = %+v, want s1 alone", sessions)
	}
}

func TestReadDoc(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json": `{"status":"coding","title":"Demo"}`,
		".bonsai/tasks/demo/prd.md":    "# Demo\n\nText with unicode: 任务 🌳\n",
	})
	// design.md is a directory here: a name that is not a plain file reads as
	// no doc.
	if err := os.MkdirAll(filepath.Join(root, ".bonsai", "tasks", "demo", "design.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := New(root, "test", "")

	path, content, code := s.readDoc("demo", "prd.md")
	if code != "" {
		t.Fatalf("readDoc = %q, want success", code)
	}
	if path != ".bonsai/tasks/demo/prd.md" {
		t.Errorf("path = %q, want the relative slash form", path)
	}
	if !strings.Contains(content, "任务") || !strings.Contains(content, "🌳") {
		t.Errorf("content = %q, want the unicode intact", content)
	}

	// implement.md is one of the three names but was not written here.
	if _, _, code := s.readDoc("demo", "implement.md"); code != "not-found" {
		t.Errorf("missing file = %q, want not-found", code)
	}
	if _, _, code := s.readDoc("demo", "design.md"); code != "not-found" {
		t.Errorf("a directory named design.md = %q, want not-found", code)
	}
	for _, bad := range []string{"", ".", "..", "archive", "../demo", "sub/demo", `a\b`} {
		if _, _, code := s.readDoc(bad, "prd.md"); code != "bad-request" {
			t.Errorf("task %q = %q, want bad-request", bad, code)
		}
	}
	for _, bad := range []string{"", "readme.md", "PRD.md"} {
		if _, _, code := s.readDoc("demo", bad); code != "bad-request" {
			t.Errorf("name %q = %q, want bad-request", bad, code)
		}
	}

	// Over three times the unit ceiling in bytes is refused without reading.
	big := filepath.Join(root, ".bonsai", "tasks", "demo", "implement.md")
	if err := os.WriteFile(big, make([]byte, maxDocBytes+1), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, code := s.readDoc("demo", "implement.md"); code != "file-too-large" {
		t.Errorf("over the byte ceiling = %q, want file-too-large", code)
	}

	// Under it the content decides: 2,000,001 ASCII units are one too many,
	// 2,000,000 are fine, and astral code points count as two.
	if err := os.WriteFile(big, make([]byte, maxDocUnits+1), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, code := s.readDoc("demo", "implement.md"); code != "file-too-large" {
		t.Errorf("%d ASCII units = %q, want file-too-large", maxDocUnits+1, code)
	}
	if err := os.WriteFile(big, make([]byte, maxDocUnits), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, code := s.readDoc("demo", "implement.md"); code != "" {
		t.Errorf("%d ASCII units = %q, want success", maxDocUnits, code)
	}
	astral := strings.Repeat("🌳", maxDocUnits/2+1) // one unit over, in half the bytes
	if err := os.WriteFile(big, []byte(astral), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, code := s.readDoc("demo", "implement.md"); code != "file-too-large" {
		t.Errorf("astral units over the ceiling = %q, want file-too-large", code)
	}

	// A doc of a project that is not one is not found.
	none := New(t.TempDir(), "test", "")
	if _, _, code := none.readDoc("demo", "prd.md"); code != "not-found" {
		t.Errorf("doc without a project = %q, want not-found", code)
	}
}
