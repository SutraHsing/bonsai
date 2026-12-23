package task

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// FindRoot walks up from the current directory to the nearest ancestor that
// holds a .bonsai/ directory, the project root marker.
func FindRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return FindRootFrom(dir)
}

// FindRootFrom walks up from dir to the nearest ancestor that holds a .bonsai/
// directory, the project root marker. dir is made absolute first, so a
// relative starting point resolves against the current directory.
func FindRootFrom(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if fi, err := os.Stat(filepath.Join(dir, ".bonsai")); err == nil && fi.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no .bonsai directory found in this or any parent directory")
		}
		dir = parent
	}
}

// Entry pairs a task directory name with its loaded task.json.
type Entry struct {
	Dir  string
	Task Task
}

// Store reads and writes the task.json files under one project's
// .bonsai/tasks/. Every write goes through Save so the file format stays
// canonical (json indented two spaces, newline-terminated, like
// .bonsai/assets.json).
type Store struct {
	root     string
	tasksDir string
}

// NewStore returns a Store for the project at root.
func NewStore(root string) *Store {
	return &Store{root: root, tasksDir: filepath.Join(root, ".bonsai", "tasks")}
}

func (s *Store) dir(name string) string  { return filepath.Join(s.tasksDir, name) }
func (s *Store) file(name string) string { return filepath.Join(s.dir(name), "task.json") }
func (s *Store) load(name string) (Task, error) {
	data, err := os.ReadFile(s.file(name))
	if err != nil {
		return Task{}, err
	}
	var t Task
	if err := json.Unmarshal(data, &t); err != nil {
		return Task{}, fmt.Errorf("%s: %w", s.file(name), err)
	}
	return t, nil
}

// List scans every task directory under .bonsai/tasks, skipping archive/.
// Directories without a task.json are ignored; a malformed task.json is an
// error. Finished tasks are included; filtering by status is the caller's.
func (s *Store) List() ([]Entry, error) {
	dirs, err := os.ReadDir(s.tasksDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("no tasks directory at %s (create one with 'bonsai task new <slug> <title>')", s.tasksDir)
		}
		return nil, fmt.Errorf("reading %s: %w", s.tasksDir, err)
	}
	var entries []Entry
	for _, d := range dirs {
		if !d.IsDir() || d.Name() == "archive" {
			continue
		}
		t, err := s.load(d.Name())
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		entries = append(entries, Entry{Dir: d.Name(), Task: t})
	}
	return entries, nil
}

// Load reads one task's task.json.
func (s *Store) Load(name string) (Task, error) { return s.load(name) }

// Save rewrites the task's task.json with t. The indentation is what makes a
// field change legible in the diff and to a session reading the file.
func (s *Store) Save(name string, t Task) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.file(name), append(data, '\n'), 0o644)
}

// Resolve maps a task argument to a task directory name. An empty argument
// selects the single unfinished task; a non-empty one matches a directory
// name exactly, else the slug (directory name minus its MM-DD- prefix)
// uniquely. Anything else is an error listing the candidates.
func (s *Store) Resolve(arg string) (string, error) {
	entries, err := s.List()
	if err != nil {
		return "", err
	}
	if arg == "" {
		var unfinished []Entry
		for _, e := range entries {
			if e.Task.Status != StatusFinished {
				unfinished = append(unfinished, e)
			}
		}
		switch len(unfinished) {
		case 1:
			return unfinished[0].Dir, nil
		case 0:
			return "", errors.New("no unfinished task")
		default:
			return "", fmt.Errorf("multiple unfinished tasks, specify one:\n%s", candidates(unfinished))
		}
	}
	if i := slices.IndexFunc(entries, func(e Entry) bool { return e.Dir == arg }); i >= 0 {
		return entries[i].Dir, nil
	}
	var matches []Entry
	for _, e := range entries {
		if slug(e.Dir) == arg {
			matches = append(matches, e)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0].Dir, nil
	case 0:
		return "", fmt.Errorf("no task matching %q", arg)
	default:
		return "", fmt.Errorf("%q matches multiple tasks, specify one:\n%s", arg, candidates(matches))
	}
}

// slug strips the MM-DD- date prefix from a task directory name; a name
// without that prefix is its own slug.
func slug(name string) string {
	if len(name) > 6 && name[2] == '-' && name[5] == '-' &&
		isDigits(name[0:2]) && isDigits(name[3:5]) {
		return name[6:]
	}
	return name
}

func isDigits(b string) bool {
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func candidates(entries []Entry) string {
	var b strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&b, "  %s\t%s\t%s\n", e.Dir, e.Task.Status, e.Task.Title)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// New creates .bonsai/tasks/{MM-DD-slug} with an initial planning task.json,
// dated today. The tasks directory is created if absent.
func (s *Store) New(taskSlug, title string) (string, error) {
	if !validSlug(taskSlug) {
		return "", fmt.Errorf("invalid task slug %q", taskSlug)
	}
	if title == "" {
		return "", errors.New("task title must not be empty")
	}
	name := time.Now().Format("01-02") + "-" + taskSlug
	if _, err := os.Stat(s.dir(name)); err == nil {
		return "", fmt.Errorf("task %s already exists", name)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := os.MkdirAll(s.dir(name), 0o755); err != nil {
		return "", err
	}
	if err := s.Save(name, Task{Status: StatusPlanning, Title: title}); err != nil {
		return "", err
	}
	return name, nil
}

// validSlug reports whether s can name a task directory: one path element,
// and a legal file name on every supported system — task directories are
// shared through git, where a trailing dot or space is dropped on Windows and
// the reserved characters cannot be checked out at all.
func validSlug(s string) bool {
	if s == "" || s == "." || s == ".." {
		return false
	}
	if strings.ContainsAny(s, `/\`) || strings.HasSuffix(s, ".") || strings.HasSuffix(s, " ") {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"|?*`, r) {
			return false
		}
	}
	return true
}
