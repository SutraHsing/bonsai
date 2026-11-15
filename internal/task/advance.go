package task

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// gate checks the machine-checkable preconditions of one transition; dir is
// the task directory. Gates cover file completeness only — semantic readiness
// stays with the phase skills.
type gate func(dir string) error

// gates maps a source status to its transition gate. Statuses without an
// entry advance freely.
var gates = map[string]gate{
	StatusPlanning: planningGate,
}

// planningGate requires the planning artifacts: prd.md and implement.md
// written, and context.jsonl holding at least one entry.
func planningGate(dir string) error {
	for _, name := range []string{"prd.md", "implement.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("missing %s", name)
		}
	}
	n, err := manifestEntries(filepath.Join(dir, "context.jsonl"))
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("context.jsonl has no entries")
	}
	return nil
}

// manifestEntries counts the JSON-object lines in a .jsonl manifest; blank
// lines are ignored, a line that is not a JSON object is an error.
func manifestEntries(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, fmt.Errorf("missing %s", filepath.Base(path))
		}
		return 0, err
	}
	defer f.Close()

	n := 0
	sc := bufio.NewScanner(f)
	for lineno := 1; sc.Scan(); lineno++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			return 0, fmt.Errorf("%s:%d: %w", filepath.Base(path), lineno, err)
		}
		n++
	}
	if err := sc.Err(); err != nil {
		return 0, fmt.Errorf("reading %s: %w", path, err)
	}
	return n, nil
}

// Advance moves a task to its next status after passing the transition gate,
// and rewrites task.json. finished is terminal; finishing→finished stamps
// FinishedAt (RFC 3339).
func (s *Store) Advance(name string) (Task, error) {
	t, err := s.load(name)
	if err != nil {
		return Task{}, err
	}
	nextStatus, ok := next[t.Status]
	if !ok {
		return Task{}, fmt.Errorf("task %s: cannot advance from %q", name, t.Status)
	}
	if g, ok := gates[t.Status]; ok {
		if err := g(s.dir(name)); err != nil {
			return Task{}, fmt.Errorf("task %s: %s -> %s gate failed: %w", name, t.Status, nextStatus, err)
		}
	}
	t.Status = nextStatus
	if nextStatus == StatusFinished {
		t.FinishedAt = time.Now().Format(time.RFC3339)
	}
	if err := s.Save(name, t); err != nil {
		return Task{}, err
	}
	return t, nil
}
