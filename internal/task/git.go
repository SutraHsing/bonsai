package task

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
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
