package panel

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The detector over real file changes. Each wait is bounded: a change is
// heard of within two seconds, and quiet stretches are asserted for a second
// at most, so a bug fails the test instead of hanging it.

const projectJSON = `{"status":"coding","title":"Demo"}`

type watcherHarness struct {
	w        *watcher
	taskFile string
	notifies chan struct{}
}

func startWatcher(t *testing.T, files map[string]string) *watcherHarness {
	t.Helper()
	root := writeProject(t, files)
	h := &watcherHarness{
		w:        newWatcher(root),
		taskFile: filepath.Join(root, ".bonsai", "tasks", "demo", "task.json"),
		notifies: make(chan struct{}, 16),
	}
	h.w.notify = func() { h.notifies <- struct{}{} }
	t.Cleanup(h.w.Stop)
	return h
}

func (h *watcherHarness) touchTask(t *testing.T, content string) {
	t.Helper()
	if err := os.WriteFile(h.taskFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (h *watcherHarness) waitNotify(t *testing.T) {
	t.Helper()
	select {
	case <-h.notifies:
	case <-time.After(2 * time.Second):
		t.Fatal("no notification within two seconds")
	}
}

func (h *watcherHarness) waitQuiet(t *testing.T) {
	t.Helper()
	select {
	case <-h.notifies:
		t.Fatal("a notification arrived where none was expected")
	case <-time.After(700 * time.Millisecond):
	}
}

func TestWatcherNotifiesOnChange(t *testing.T) {
	t.Parallel()
	h := startWatcher(t, map[string]string{
		".bonsai/tasks/demo/task.json":            projectJSON,
		".bonsai/.runtime/sessions/zcode-s1.json": `{"task":"demo"}`,
	})
	h.w.Start()
	h.waitQuiet(t) // the baseline is taken at start; a still project says nothing
	if got := h.w.Revision(); got != 0 {
		t.Fatalf("revision = %d, want 0 before the first change", got)
	}

	h.touchTask(t, `{"status":"reviewing","title":"Demo"}`)
	h.waitNotify(t)
	if got := h.w.Revision(); got != 1 {
		t.Fatalf("revision = %d, want 1 after the change", got)
	}

	// A second change is a second notification.
	h.touchTask(t, `{"status":"finishing","title":"Demo"}`)
	h.waitNotify(t)
	if got := h.w.Revision(); got != 2 {
		t.Fatalf("revision = %d, want 2 after two changes", got)
	}
	h.waitQuiet(t)
}

func TestWatcherSilentWithoutStartAndAfterStop(t *testing.T) {
	t.Parallel()
	h := startWatcher(t, map[string]string{".bonsai/tasks/demo/task.json": projectJSON})

	// No subscribers, no polling: a change is not seen.
	h.touchTask(t, `{"status":"reviewing","title":"Demo"}`)
	h.waitQuiet(t)

	h.w.Start()
	h.w.Stop()
	// A comparison in progress may finish after Stop; wait out a round before
	// changing anything, so its answer cannot race the change.
	time.Sleep(watchInterval + 100*time.Millisecond)
	h.touchTask(t, `{"status":"finishing","title":"Demo"}`)
	h.waitQuiet(t)
	if got := h.w.Revision(); got != 0 {
		t.Fatalf("revision = %d, want 0: nothing was notified", got)
	}
}

func TestWatcherRestartTakesAFreshBaseline(t *testing.T) {
	t.Parallel()
	h := startWatcher(t, map[string]string{".bonsai/tasks/demo/task.json": projectJSON})
	h.w.Start()
	h.w.Stop()
	time.Sleep(watchInterval + 100*time.Millisecond)

	// The change while stopped belongs to the next baseline: a restart says
	// nothing about it.
	h.touchTask(t, `{"status":"reviewing","title":"Demo"}`)
	h.w.Start()
	h.waitQuiet(t)

	// And the next change after the restart is a change again.
	h.touchTask(t, `{"status":"finishing","title":"Demo"}`)
	h.waitNotify(t)
}

func TestWatcherSeesRootsRecordsAndDocs(t *testing.T) {
	t.Parallel()
	// Every kind of line the fingerprint reads: a change of each is heard of.
	h := startWatcher(t, map[string]string{
		".bonsai/tasks/demo/task.json": projectJSON,
		".bonsai/tasks/demo/prd.md":    "# Demo\n",
	})
	h.w.Start()
	h.waitQuiet(t)

	// A new task directory, directly under tasks/ where the fingerprint lists
	// the entries.
	tasksDir := filepath.Dir(filepath.Dir(h.taskFile))
	if err := os.MkdirAll(filepath.Join(tasksDir, "next"), 0o755); err != nil {
		t.Fatal(err)
	}
	h.waitNotify(t)

	// A new record, in a sessions directory this fixture had none of.
	sessionsDir := filepath.Join(filepath.Dir(h.taskFile), "..", "..", ".runtime", "sessions")
	if err := os.MkdirAll(sessionsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sessionsDir, "zcode-s1.json"), []byte(`{"task":"demo"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	h.waitNotify(t)

	// A task doc arriving.
	if err := os.WriteFile(filepath.Join(filepath.Dir(h.taskFile), "implement.md"), []byte("# Plan\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.waitNotify(t)

	// A file the snapshot does not read says nothing.
	if err := os.WriteFile(filepath.Join(filepath.Dir(h.taskFile), "notes.txt"), []byte("unrelated"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.waitQuiet(t)

	// bonsai init where there was none: the root line changes. A fresh
	// watcher, since the running one holds its own directory.
	h.w.Stop()
	outside := t.TempDir()
	second := newWatcher(outside)
	second.notify = func() { h.notifies <- struct{}{} }
	t.Cleanup(second.Stop)
	second.Start()
	h.waitQuiet(t)
	if err := os.MkdirAll(filepath.Join(outside, ".bonsai"), 0o755); err != nil {
		t.Fatal(err)
	}
	h.waitNotify(t)
}

func TestFingerprintDistinguishesStates(t *testing.T) {
	root := writeProject(t, map[string]string{
		".bonsai/tasks/demo/task.json":            projectJSON,
		".bonsai/.runtime/sessions/zcode-s1.json": `{"task":"demo"}`,
	})
	w := newWatcher(root)
	base := w.fingerprint()

	// The same tree hashes the same.
	if again := w.fingerprint(); again != base {
		t.Fatal("the same tree fingerprinted differently")
	}

	// A rewrite of task.json with the same size moves the modification time —
	// with a sleep, since the precision is the file system's and one write
	// may land inside the previous write's nanosecond.
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(root, ".bonsai", "tasks", "demo", "task.json"), []byte(`{"status":"reviewing"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if again := w.fingerprint(); again == base {
		t.Fatal("a changed task.json did not move the fingerprint")
	}
}
