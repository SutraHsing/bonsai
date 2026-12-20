package task

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// gate checks the machine-checkable preconditions of one transition; root is
// the project root, dir the task directory. Gates cover file completeness
// only — semantic readiness stays with the phase skills.
type gate func(root, dir string) error

// gates maps a source status to its transition gate. Statuses without an
// entry advance freely.
var gates = map[string]gate{
	StatusPlanning: planningGate,
}

// planningGate requires the planning artifacts: prd.md and implement.md
// written, the task docs holding at least one inline ref, and every ref's
// file part present under the project root.
func planningGate(root, dir string) error {
	for _, name := range []string{"prd.md", "implement.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("missing %s", name)
		}
	}
	refs, err := ExtractRefs(dir)
	if err != nil {
		return err
	}
	if len(refs) == 0 {
		return errors.New("no refs in the task docs")
	}
	return checkRefPaths(root, refs)
}

// Advance moves a task to its next status after passing the transition gate,
// and rewrites task.json. planning→coding also records where the task's
// changes start — Base and Branch, read from HEAD once the file gate holds —
// and fails, task.json untouched, where HEAD cannot be resolved. finished is
// terminal; finishing→finished stamps FinishedAt (RFC 3339) and drops the
// session records naming the task, so no session is led back to it.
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
		if err := g(s.root, s.dir(name)); err != nil {
			return Task{}, fmt.Errorf("task %s: %s -> %s gate failed: %w", name, t.Status, nextStatus, err)
		}
	}
	if nextStatus == StatusCoding {
		base, branch, err := head(s.root)
		if err != nil {
			return Task{}, fmt.Errorf("task %s: %s -> %s gate failed: cannot resolve HEAD: %w", name, t.Status, nextStatus, err)
		}
		t.Base, t.Branch = base, branch
	}
	t.Status = nextStatus
	if nextStatus == StatusFinished {
		t.FinishedAt = time.Now().Format(time.RFC3339)
	}
	if err := s.Save(name, t); err != nil {
		return Task{}, err
	}
	if nextStatus == StatusFinished {
		s.unbind(name)
	}
	return t, nil
}
