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
// and fails, task.json untouched, where HEAD cannot be resolved. A non-empty
// worktree is the task's linked worktree as --worktree gave it: it is checked
// against the repository's list first (linkedWorktree), then Base and Branch
// are read from its HEAD, and its path relative to the project root is
// recorded as Worktree. Only that one transition takes it — the option is
// refused, nothing written, from any later status — and empty leaves
// everything as it was. finished is terminal; finishing→finished stamps
// FinishedAt (RFC 3339) and drops the session records naming the task, so no
// session is led back to it.
func (s *Store) Advance(name, worktree string) (Task, error) {
	t, err := s.load(name)
	if err != nil {
		return Task{}, err
	}
	nextStatus, ok := next[t.Status]
	if !ok {
		return Task{}, fmt.Errorf("task %s: cannot advance from %q", name, t.Status)
	}
	if worktree != "" && t.Status != StatusPlanning {
		// Silently ignoring the option would read as recorded.
		return Task{}, fmt.Errorf("task %s: --worktree is recorded only as a task enters coding, not from %s", name, t.Status)
	}
	if g, ok := gates[t.Status]; ok {
		if err := g(s.root, s.dir(name)); err != nil {
			return Task{}, fmt.Errorf("task %s: %s -> %s gate failed: %w", name, t.Status, nextStatus, err)
		}
	}
	if nextStatus == StatusCoding {
		codeDir := s.root // the directory whose HEAD is read
		if worktree != "" {
			codeDir, err = linkedWorktree(s.root, worktree)
			if err != nil {
				return Task{}, fmt.Errorf("task %s: %s -> %s gate failed: --worktree %s: %w", name, t.Status, nextStatus, worktree, err)
			}
			t.Worktree = worktreePath(s.root, codeDir)
		}
		base, branch, err := head(codeDir)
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

// worktreePath is a worktree as task.json records it: relative to the project
// root — `../bonsai-worktrees/12-21-demo`, reading like the convention that
// put it there — so the file, once archived into git, carries no path of the
// machine it was written on. Where no relative path exists (another volume,
// on Windows), the absolute one is recorded.
func worktreePath(root, worktree string) string {
	rel, err := filepath.Rel(root, worktree)
	if err != nil {
		return worktree
	}
	return rel
}
