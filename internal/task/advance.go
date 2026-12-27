package task

import (
	"errors"
	"fmt"
	"os"
	"path"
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

// planningGate requires the planning artifacts: prd.md written, the task
// docs holding at least one inline ref, and every ref's file part present
// under the project root. Which other documents a task writes is judged in
// the planning skill, not here.
func planningGate(root, dir string) error {
	if _, err := os.Stat(filepath.Join(dir, "prd.md")); err != nil {
		return errors.New("missing prd.md")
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
// FinishedAt (RFC 3339) and moves the task directory to
// .bonsai/tasks/archive/<YYYY-MM>/<name>, the month taken from the same
// moment. Where the destination exists or the archive directory cannot be
// created or the move fails, the task stays finishing and task.json is left
// as it was. Only after the move does it drop the session records naming the
// task, so no session is led back to it.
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
	from := t.Status
	t.Status = nextStatus
	if nextStatus == StatusFinished {
		return s.archiveFinished(name, t, from)
	}
	if err := s.Save(name, t); err != nil {
		return Task{}, err
	}
	return t, nil
}

// archiveFinished completes finishing→finished: it stamps FinishedAt and
// writes task.json in place first, so a crash before the move leaves the task
// findable by status, finished; then moves the task directory, task.json
// along with it, to .bonsai/tasks/archive/<YYYY-MM>/<name> — month from the
// same now as FinishedAt. The bytes read before the write are restored where
// the move fails. Only a successful move unbinds the task's sessions.
func (s *Store) archiveFinished(name string, t Task, from string) (Task, error) {
	now := time.Now()
	t.FinishedAt = now.Format(time.RFC3339)
	month := now.Format("2006-01")
	relDest := path.Join(".bonsai", "tasks", "archive", month, name)
	dest := filepath.Join(s.tasksDir, "archive", month, name)

	before, err := os.ReadFile(s.file(name))
	if err != nil {
		return Task{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return Task{}, fmt.Errorf("task %s: %s -> %s: creating archive directory: %w", name, from, t.Status, err)
	}
	if _, err := os.Lstat(dest); err == nil {
		return Task{}, fmt.Errorf("task %s: %s -> %s: archive destination already exists: %s", name, from, t.Status, relDest)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Task{}, fmt.Errorf("task %s: %s -> %s: checking archive destination: %w", name, from, t.Status, err)
	}
	if err := s.Save(name, t); err != nil {
		return Task{}, err
	}
	if err := os.Rename(s.dir(name), dest); err != nil {
		if restoreErr := os.WriteFile(s.file(name), before, 0o644); restoreErr != nil {
			return Task{}, fmt.Errorf("task %s: moving task directory: %v; restoring task.json: %v", name, err, restoreErr)
		}
		return Task{}, fmt.Errorf("task %s: %s -> %s: moving task directory: %w", name, from, t.Status, err)
	}
	s.unbind(name)
	return t, nil
}

// worktreePath is a worktree as task.json records it: relative to the project
// root — `../bonsai-worktrees/12-21-demo`, reading like the convention that
// put it there — in slash form on every system, so the file, once archived
// into git, carries no path of the machine it was written on and reads the
// same on Windows. Where no relative path exists (another volume, on
// Windows), the absolute one is recorded, also slash-separated.
func worktreePath(root, worktree string) string {
	rel, err := filepath.Rel(root, worktree)
	if err != nil {
		return filepath.ToSlash(worktree)
	}
	return filepath.ToSlash(rel)
}
