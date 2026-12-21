package task

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// head resolves HEAD in the repository at root into the full SHA of the commit
// it points at and the branch it is on — the base and branch a task records as
// it enters coding. branch is empty on a detached HEAD: branch --show-current
// prints nothing there, where rev-parse --abbrev-ref would print "HEAD".
// An error names why HEAD cannot be resolved: no git on PATH, no repository
// at root, or a repository without commits.
func head(root string) (base, branch string, err error) {
	base, err = gitOutput(root, "rev-parse", "--verify", "--quiet", "HEAD")
	var failed *gitError
	if errors.As(err, &failed) && failed.exit.ExitCode() == 1 {
		// --verify keeps HEAD a revision, never a path; --quiet turns the
		// unresolved case — HEAD on a branch no commit has landed on — into
		// exit 1 with nothing printed.
		return "", "", errors.New("the repository has no commits yet")
	}
	if err != nil {
		return "", "", err
	}
	branch, err = gitOutput(root, "branch", "--show-current")
	return base, branch, err
}

// linkedWorktree checks that dir — a path as given, relative to the current
// directory — is a linked worktree of the repository at root, and returns it
// as an absolute path: the place a task's code lives and whose HEAD and branch
// it records as it enters coding. git lists the repository's worktrees from
// the project root (`git worktree list --porcelain`), the main checkout first;
// dir has to be one of the rest. Both sides go through filepath.EvalSymlinks
// before they are compared: macOS hands out temporary directories under /var
// where git lists /private/var, and a symlink to the worktree is the worktree.
// An error names which of three ways dir falls short, or why git could not
// list the worktrees at all.
func linkedWorktree(root, dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		return "", errors.New("not a directory")
	}
	given, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	out, err := gitOutput(root, "worktree", "list", "--porcelain")
	if err != nil {
		return "", err
	}
	seen := 0 // worktree lines so far: the first is the main checkout
	for _, line := range strings.Split(out, "\n") {
		path, ok := strings.CutPrefix(line, "worktree ")
		if !ok {
			continue
		}
		isMain := seen == 0
		seen++
		listed, err := filepath.EvalSymlinks(path)
		if err != nil || listed != given {
			continue
		}
		if isMain {
			return "", errors.New("that is the main checkout; omit --worktree when the code lives there")
		}
		return abs, nil
	}
	return "", errors.New("not a linked worktree of this repository")
}

// gitOutput runs one git command in dir and returns its trimmed stdout. The
// error is a *gitError when git ran and failed; otherwise it names a git
// that could not run at all.
func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	// git's stderr is quoted in errors; LC_ALL=C keeps it English whatever
	// the system locale.
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output() // stderr lands in the *exec.ExitError
	if err == nil {
		return strings.TrimSpace(string(out)), nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("git not found on PATH")
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", &gitError{args: args, msg: reason(exit), exit: exit}
	}
	return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
}

// gitError is a git command that ran and failed: its arguments and the reason
// it gave, with the *exec.ExitError underneath for errors.As.
type gitError struct {
	args []string
	msg  string
	exit *exec.ExitError
}

func (e *gitError) Error() string { return "git " + strings.Join(e.args, " ") + ": " + e.msg }

func (e *gitError) Unwrap() error { return e.exit }

// reason is the first line of the failed command's stderr with its
// "fatal: " prefix dropped — the rest is usage hints — or the exit status
// when git said nothing.
func reason(exit *exec.ExitError) string {
	line, _, _ := bytes.Cut(bytes.TrimSpace(exit.Stderr), []byte("\n"))
	if msg := strings.TrimPrefix(string(line), "fatal: "); msg != "" {
		return msg
	}
	return exit.Error()
}
