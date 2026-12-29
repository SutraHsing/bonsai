package panel

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SutraHsing/bonsai/internal/task"
)

// watchInterval is how often the fingerprint is compared while subscribers
// listen: slow enough to cost nothing (a round is a few dozen stats), fast
// enough that a panel lags by at most half a second.
const watchInterval = 500 * time.Millisecond

// watcher polls the fingerprint for the state resource's subscribers, and
// keeps the revision counter the resource carries. It starts on a URI's first
// subscription and stops on its last; between times it does nothing.
type watcher struct {
	dir    string // the server's directory; the project root is found fresh per round
	notify func() // tells the subscribers; set once the server exists

	mu       sync.Mutex
	stopCh   chan struct{}
	running  bool
	revision atomic.Int64
}

func newWatcher(directory string) *watcher {
	return &watcher{dir: directory}
}

// Start begins polling. The first fingerprint is the baseline, taken here so
// a subscriber that changes a file right after its subscribe reply can rely
// on the watch being live; a difference later bumps the revision and
// notifies. Starting twice keeps the first poll running.
func (w *watcher) Start() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.running {
		return
	}
	w.running = true
	stopCh := make(chan struct{})
	w.stopCh = stopCh
	base := w.fingerprint()
	go func() {
		ticker := time.NewTicker(watchInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				current := w.fingerprint()
				if current == base {
					continue
				}
				base = current
				w.revision.Add(1)
				if w.notify != nil {
					w.notify()
				}
			}
		}
	}()
}

// Stop ends the polling; a comparison in progress finishes first, and the
// next start takes a fresh baseline.
func (w *watcher) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.running {
		return
	}
	w.running = false
	close(w.stopCh)
}

// Revision is the state resource's counter: one more with each detected
// change, so a page can tell the change it was notified of from one it slept
// through.
func (w *watcher) Revision() int64 {
	return w.revision.Load()
}

// fingerprint hashes what the snapshot reads: the project root marker, the
// tasks directory's entries (the archive excepted), the four files the
// snapshot reads in each entry, and the sessions directory's regular files —
// path, size, and modification time, sorted by path. A fingerprint changes
// when the snapshot's answer would; a task directory's other files do not
// move it. Modification-time precision is the file system's — fine enough on
// APFS and ext4 that only two advances inside one nanosecond are missed.
func (w *watcher) fingerprint() string {
	var lines []string
	root, err := task.FindRootFrom(w.dir)
	if err != nil {
		// Not a project yet: the one thing to notice is that becoming one.
		lines = append(lines, "root -")
	} else {
		lines = append(lines, "root "+root)
		lines = append(lines, taskLines(filepath.Join(root, ".bonsai", "tasks"))...)
		lines = append(lines, sessionLines(filepath.Join(root, ".bonsai", ".runtime", "sessions"))...)
	}
	slices.Sort(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return string(sum[:])
}

// taskLines describes the tasks directory: each entry but the archive by
// name, whatever it is, and each entry's task.json and task docs with their
// size and modification time, or a marker when the file is not there.
func taskLines(tasksDir string) []string {
	entries, err := os.ReadDir(tasksDir)
	if err != nil {
		return nil
	}
	watched := append([]string{"task.json"}, docNames...)
	var lines []string
	for _, e := range entries {
		if e.Name() == "archive" {
			continue
		}
		lines = append(lines, "task "+e.Name())
		for _, name := range watched {
			file := filepath.Join(tasksDir, e.Name(), name)
			if fi, err := os.Stat(file); err == nil {
				lines = append(lines, fmt.Sprintf("file %s %d %d", file, fi.Size(), fi.ModTime().UnixNano()))
			} else {
				lines = append(lines, "file "+file+" -")
			}
		}
	}
	return lines
}

// sessionLines describes the sessions directory's regular files — the only
// entries the grouping reads.
func sessionLines(sessionsDir string) []string {
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		return nil
	}
	var lines []string
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		if fi, err := e.Info(); err == nil {
			lines = append(lines, fmt.Sprintf("session %s %d %d", e.Name(), fi.Size(), fi.ModTime().UnixNano()))
		}
	}
	return lines
}
