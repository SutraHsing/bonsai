package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// requireGit skips the test where git is not installed.
func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

// runGit runs git in dir and returns its trimmed stdout, failing the test
// unless it exits 0. Identity and signing are set per command, so the commit
// needs nothing from the global configuration and touches none of it.
func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	requireGit(t)
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("git %s: %s", strings.Join(args, " "), exit.Stderr)
		}
		t.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out))
}

// gitProject makes a bare bonsai project (chdirProject) inside a git
// repository and moves into it, returning the project root: main with one
// commit, which is what advancing into coding records. README.md is that
// commit — the file planTask's ref points at.
func gitProject(t *testing.T) string {
	t.Helper()
	chdirProject(t)
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("readme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "-c", "init.defaultBranch=main", "init", "-q")
	runGit(t, root, "add", "README.md")
	runGit(t, root, "commit", "-q", "-m", "init")
	return root
}

// planTask opens a task through the CLI and writes what the planning→coding
// gate asks for — prd.md and implement.md, holding one inline ref whose file
// part exists under the project root — and returns its directory name.
func planTask(t *testing.T, slug, title string) string {
	t.Helper()
	dir := newTask(t, slug, title)
	for file, content := range map[string]string{
		"prd.md":       "# PRD\n```ref\n{\"ref\": \"README.md\"}\n```\n",
		"implement.md": "# Implement\n",
	} {
		if err := os.WriteFile(filepath.Join(".bonsai", "tasks", dir, file), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// worktreeDir is a task's worktree where the convention puts it: beside the
// repository at root, under root's own directory name.
func worktreeDir(root, name string) string {
	return filepath.Join(root, "..", filepath.Base(root)+"-worktrees", name)
}

// TestAdvanceRecordsWorktree covers --worktree through the CLI: the advance
// prints the status line, the base line, then the worktree as recorded; the
// checkout stays on main; and status repeats the record. The path is given
// the way an agent gives it, relative to the checkout the commands run in.
func TestAdvanceRecordsWorktree(t *testing.T) {
	root := gitProject(t)
	dir := planTask(t, "demo", "Demo")
	wt := worktreeDir(root, dir)
	runGit(t, root, "worktree", "add", "-q", "-b", "demo", wt, "main")
	recorded := "../" + filepath.Base(root) + "-worktrees/" + dir
	head := runGit(t, wt, "rev-parse", "HEAD")

	out, err := captureStdout(t, func() error {
		return run([]string{"task", "advance", "--worktree", recorded, dir})
	})
	if err != nil {
		t.Fatalf("advance --worktree: %v", err)
	}
	if want := dir + " -> coding\nbase: " + head + " on demo\nworktree: " + recorded + "\n"; out != want {
		t.Errorf("advance = %q, want %q", out, want)
	}
	if branch := runGit(t, root, "branch", "--show-current"); branch != "main" {
		t.Errorf("the checkout is on %q, want main: the worktree holds the branch", branch)
	}

	out, err = captureStdout(t, func() error { return run([]string{"task", "status", dir}) })
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if want := "Status: coding\nTitle: Demo\nBase: " + head + "\nBranch: demo\nWorktree: " + recorded + "\n"; out != want {
		t.Errorf("status = %q, want %q", out, want)
	}
}

// TestStatusWorktreeWithoutBranch: a worktree on a detached HEAD is recorded
// with no branch — the advance says so under its base line — and status
// still says where the code is.
func TestStatusWorktreeWithoutBranch(t *testing.T) {
	root := gitProject(t)
	dir := planTask(t, "demo", "Demo")
	wt := worktreeDir(root, dir)
	runGit(t, root, "worktree", "add", "-q", "--detach", wt, "main")
	recorded := "../" + filepath.Base(root) + "-worktrees/" + dir
	head := runGit(t, wt, "rev-parse", "HEAD")

	out, err := captureStdout(t, func() error {
		return run([]string{"task", "advance", "--worktree", wt, dir})
	})
	if err != nil {
		t.Fatalf("advance --worktree: %v", err)
	}
	if want := dir + " -> coding\nbase: " + head + " (detached HEAD)\nworktree: " + recorded + "\n"; out != want {
		t.Errorf("advance = %q, want %q", out, want)
	}

	out, err = captureStdout(t, func() error { return run([]string{"task", "status", dir}) })
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if want := "Status: coding\nTitle: Demo\nBase: " + head + "\nWorktree: " + recorded + "\n"; out != want {
		t.Errorf("status = %q, want %q", out, want)
	}
}

// TestAdvanceWorktreeAfterTaskIsUsageError pins the argument order: the
// option comes before the task. flag stops at the first non-flag argument, so
// --worktree written after the task is left among the arguments, and the
// command answers with its usage, prints nothing on stdout, and moves
// nothing — however valid the path.
func TestAdvanceWorktreeAfterTaskIsUsageError(t *testing.T) {
	root := gitProject(t)
	dir := planTask(t, "demo", "Demo")
	wt := worktreeDir(root, dir)
	runGit(t, root, "worktree", "add", "-q", "-b", "demo", wt, "main")
	file := filepath.Join(".bonsai", "tasks", dir, "task.json")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"task", "advance", dir, "--worktree", wt},
		{"task", "advance", dir, "--worktree=" + wt},
	} {
		stdout, _, err := captureOutput(t, func() error { return run(args) })
		if err == nil || !strings.Contains(err.Error(), "too many arguments") || !strings.Contains(err.Error(), taskUsage) {
			t.Errorf("run(%q) = %v, want the usage error", args, err)
		}
		if stdout != "" {
			t.Errorf("run(%q) printed %q, want nothing", args, stdout)
		}
	}
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(after, before) {
		t.Errorf("task.json changed under a refused advance (%v):\n%s", err, after)
	}
}

// TestAdvanceFlagMistakeIsUsageError: a flag that cannot be read — a
// --worktree without its value, an unknown flag — is a usage error too. The
// usage printed on stderr is the command's own one line, stdout stays empty,
// and nothing moves.
func TestAdvanceFlagMistakeIsUsageError(t *testing.T) {
	gitProject(t)
	dir := planTask(t, "demo", "Demo")
	file := filepath.Join(".bonsai", "tasks", dir, "task.json")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"task", "advance", "--worktree"}, "flag needs an argument"},
		{[]string{"task", "advance", "--bogus", dir}, "flag provided but not defined"},
	} {
		stdout, stderr, err := captureOutput(t, func() error { return run(tt.args) })
		if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(stderr, advanceUsage) {
			t.Errorf("run(%q) = %v, stderr %q; want %q and the usage", tt.args, err, stderr, tt.want)
		}
		if stdout != "" {
			t.Errorf("run(%q) printed %q, want nothing", tt.args, stdout)
		}
	}
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(after, before) {
		t.Errorf("task.json changed under a refused advance (%v):\n%s", err, after)
	}
}

// TestAdvanceEmptyWorktreeIsUsageError: --worktree given an empty value is
// not the option left out. Advance takes an empty string as no option, so
// let through, it would record the checkout as the task's base and print no
// worktree line — the one transition that records one, spent on an empty
// variable. It is a usage error: the reason and the command's own usage
// travel in the error, stdout stays empty, and nothing moves.
func TestAdvanceEmptyWorktreeIsUsageError(t *testing.T) {
	gitProject(t)
	dir := planTask(t, "demo", "Demo")
	file := filepath.Join(".bonsai", "tasks", dir, "task.json")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"task", "advance", "--worktree", "", dir},
		{"task", "advance", "--worktree=", dir},
	} {
		stdout, _, err := captureOutput(t, func() error { return run(args) })
		if err == nil || !strings.Contains(err.Error(), "--worktree needs a directory") || !strings.Contains(err.Error(), advanceUsage) {
			t.Errorf("run(%q) = %v, want the usage error naming the empty --worktree", args, err)
		}
		if stdout != "" {
			t.Errorf("run(%q) printed %q, want nothing", args, stdout)
		}
	}
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(after, before) {
		t.Errorf("task.json changed under a refused advance (%v):\n%s", err, after)
	}
	out, err := captureStdout(t, func() error { return run([]string{"task", "status", dir}) })
	if err != nil || !strings.HasPrefix(out, "Status: planning\n") {
		t.Errorf("status = %q, %v; want the task still in planning", out, err)
	}
}

// TestAdvanceWithoutWorktree is the other side of the empty value refused
// above: the option left out is the flow that works in the checkout, and the
// command carries on as before — the task moves to coding, base and branch
// come from the checkout's HEAD, and neither the advance nor status speaks of
// a worktree. The CLI cannot tell a forgotten option from this and does not
// try; the refusal above is for the option given with nothing.
func TestAdvanceWithoutWorktree(t *testing.T) {
	root := gitProject(t)
	dir := planTask(t, "demo", "Demo")
	head := runGit(t, root, "rev-parse", "HEAD")

	out, err := captureStdout(t, func() error { return run([]string{"task", "advance", dir}) })
	if err != nil {
		t.Fatalf("advance: %v", err)
	}
	if want := dir + " -> coding\nbase: " + head + " on main\n"; out != want {
		t.Errorf("advance = %q, want %q", out, want)
	}
	data, err := os.ReadFile(filepath.Join(".bonsai", "tasks", dir, "task.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "worktree") {
		t.Errorf("task.json speaks of a worktree:\n%s", data)
	}

	out, err = captureStdout(t, func() error { return run([]string{"task", "status", dir}) })
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if want := "Status: coding\nTitle: Demo\nBase: " + head + "\nBranch: main\n"; out != want {
		t.Errorf("status = %q, want %q", out, want)
	}
}

// TestAdvanceRefusesWorktree: a path that is no linked worktree of this
// repository stops the advance with the reason, nothing on stdout, and
// task.json as it was — and the task stays in planning.
func TestAdvanceRefusesWorktree(t *testing.T) {
	root := gitProject(t)
	dir := planTask(t, "demo", "Demo")
	file := filepath.Join(".bonsai", "tasks", dir, "task.json")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		path string
		want string
	}{
		{"the main checkout", root, "that is the main checkout"},
		{"a directory in the repository", ".bonsai", "not a linked worktree"},
		{"a path that does not exist", filepath.Join(root, "missing"), "not a directory"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stdout, _, err := captureOutput(t, func() error {
				return run([]string{"task", "advance", "--worktree", tt.path, dir})
			})
			if err == nil || !strings.Contains(err.Error(), "planning -> coding gate failed: --worktree "+tt.path+": "+tt.want) {
				t.Errorf("advance --worktree %s = %v, want the gate failing on it: %s", tt.path, err, tt.want)
			}
			if stdout != "" {
				t.Errorf("advance --worktree %s printed %q, want nothing", tt.path, stdout)
			}
		})
	}
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(after, before) {
		t.Errorf("task.json changed under a refused advance (%v):\n%s", err, after)
	}
	out, err := captureStdout(t, func() error { return run([]string{"task", "status", dir}) })
	if err != nil || !strings.HasPrefix(out, "Status: planning\n") {
		t.Errorf("status = %q, %v; want the task still in planning", out, err)
	}
}

// TestAdvanceWorktreeOnlyWhenEnteringCoding: --worktree is recorded by the
// one transition into coding. Once there, the option is refused by name, the
// task stays where it is, and nothing is printed on stdout.
func TestAdvanceWorktreeOnlyWhenEnteringCoding(t *testing.T) {
	root := gitProject(t)
	dir := planTask(t, "demo", "Demo")
	wt := worktreeDir(root, dir)
	runGit(t, root, "worktree", "add", "-q", "-b", "demo", wt, "main")
	if _, err := captureStdout(t, func() error {
		return run([]string{"task", "advance", "--worktree", wt, dir})
	}); err != nil {
		t.Fatalf("advance into coding: %v", err)
	}
	file := filepath.Join(".bonsai", "tasks", dir, "task.json")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	stdout, _, err := captureOutput(t, func() error {
		return run([]string{"task", "advance", "--worktree", wt, dir})
	})
	if err == nil || !strings.Contains(err.Error(), "--worktree is recorded only as a task enters coding, not from coding") {
		t.Errorf("advance --worktree on a task in coding = %v, want the error naming the status", err)
	}
	if stdout != "" {
		t.Errorf("advance printed %q, want nothing", stdout)
	}
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(after, before) {
		t.Errorf("task.json changed under a refused advance (%v):\n%s", err, after)
	}
	out, err := captureStdout(t, func() error { return run([]string{"task", "status", dir}) })
	if err != nil || !strings.HasPrefix(out, "Status: coding\n") {
		t.Errorf("status = %q, %v; want the task still in coding", out, err)
	}
}

// TestAdvanceToFinishedArchives covers the last transition through the CLI:
// the advance prints the status, base and archived lines; the task directory
// has moved under .bonsai/tasks/archive/<month>/ and is no longer listed; and
// nothing was committed — the archive stays untracked in the worktree.
func TestAdvanceToFinishedArchives(t *testing.T) {
	root := gitProject(t)
	dir := planTask(t, "demo", "Demo")
	head := runGit(t, root, "rev-parse", "HEAD")
	for _, status := range []string{"coding", "reviewing", "finishing"} {
		out, err := captureStdout(t, func() error { return run([]string{"task", "advance", dir}) })
		if err != nil {
			t.Fatalf("advance to %s: %v", status, err)
		}
		if !strings.Contains(out, dir+" -> "+status+"\n") {
			t.Errorf("advance to %s = %q, want the move named", status, out)
		}
	}

	out, err := captureStdout(t, func() error { return run([]string{"task", "advance", dir}) })
	if err != nil {
		t.Fatalf("advance to finished: %v", err)
	}
	month := time.Now().Format("2006-01")
	if want := dir + " -> finished\nbase: " + head + " on main\narchived: .bonsai/tasks/archive/" + month + "/" + dir + "\n"; out != want {
		t.Errorf("advance = %q, want %q", out, want)
	}
	if _, err := os.Lstat(filepath.Join(".bonsai", "tasks", dir)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("active directory still there: lstat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(".bonsai", "tasks", "archive", month, dir)); err != nil {
		t.Errorf("archive directory missing: %v", err)
	}
	out, err = captureStdout(t, func() error { return run([]string{"task", "list"}) })
	if err != nil || out != "" {
		t.Errorf("task list = %q, %v; want empty", out, err)
	}
	if count := runGit(t, root, "rev-list", "--count", "HEAD"); count != "1" {
		t.Errorf("commit count = %s, want 1", count)
	}
	if status := runGit(t, root, "status", "--porcelain"); !strings.Contains(status, "?? .bonsai/") {
		t.Errorf("git status = %q, want ?? .bonsai/", status)
	}
}

// TestAdvanceToFinishedOutputOrderWithWorktree: a task with a worktree
// reaches finished printing its status, base, worktree, then the archive
// line — the archive line always last.
func TestAdvanceToFinishedOutputOrderWithWorktree(t *testing.T) {
	root := gitProject(t)
	dir := planTask(t, "demo", "Demo")
	wt := worktreeDir(root, dir)
	runGit(t, root, "worktree", "add", "-q", "-b", "demo", wt, "main")
	recorded := "../" + filepath.Base(root) + "-worktrees/" + dir
	head := runGit(t, wt, "rev-parse", "HEAD")

	out, err := captureStdout(t, func() error {
		return run([]string{"task", "advance", "--worktree", recorded, dir})
	})
	if err != nil {
		t.Fatalf("advance --worktree: %v", err)
	}
	if want := dir + " -> coding\nbase: " + head + " on demo\nworktree: " + recorded + "\n"; out != want {
		t.Errorf("advance into coding = %q, want %q", out, want)
	}
	for _, status := range []string{"reviewing", "finishing"} {
		out, err = captureStdout(t, func() error { return run([]string{"task", "advance", dir}) })
		if err != nil {
			t.Fatalf("advance to %s: %v", status, err)
		}
		if !strings.Contains(out, dir+" -> "+status+"\n") {
			t.Errorf("advance to %s = %q, want the move named", status, out)
		}
	}
	out, err = captureStdout(t, func() error { return run([]string{"task", "advance", dir}) })
	if err != nil {
		t.Fatalf("advance to finished: %v", err)
	}
	month := time.Now().Format("2006-01")
	if want := dir + " -> finished\nbase: " + head + " on demo\nworktree: " + recorded + "\narchived: .bonsai/tasks/archive/" + month + "/" + dir + "\n"; out != want {
		t.Errorf("advance = %q, want %q", out, want)
	}
}

// TestAdvanceToFinishedBare: a task with no base and no worktree — written
// straight to finishing — prints only the status line and the archive line.
func TestAdvanceToFinishedBare(t *testing.T) {
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")
	taskJSON := filepath.Join(".bonsai", "tasks", dir, "task.json")
	if err := os.WriteFile(taskJSON, []byte("{\n  \"status\": \"finishing\",\n  \"title\": \"Demo\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := captureStdout(t, func() error { return run([]string{"task", "advance", dir}) })
	if err != nil {
		t.Fatalf("advance to finished: %v", err)
	}
	month := time.Now().Format("2006-01")
	if want := dir + " -> finished\narchived: .bonsai/tasks/archive/" + month + "/" + dir + "\n"; out != want {
		t.Errorf("advance = %q, want %q", out, want)
	}
}

// TestAdvanceUsageText pins the usage as written: the advance lines in the
// task usage — the command on one line, its description on the next, where
// every other description starts — the status line naming the worktree, and
// the one-line usage of the command itself.
func TestAdvanceUsageText(t *testing.T) {
	if want := "  advance [--worktree <dir>] [task]\n" + strings.Repeat(" ", 24) + "move a task to its next status; finished archives the task directory\n"; !strings.Contains(taskUsage, want) {
		t.Errorf("taskUsage lacks\n%q\n%s", want, taskUsage)
	}
	if want := "  status [task]         print a task's status, title, base, branch and worktree\n"; !strings.Contains(taskUsage, want) {
		t.Errorf("taskUsage lacks\n%q\n%s", want, taskUsage)
	}
	if advanceUsage != "usage: bonsai task advance [--worktree <dir>] [task]" {
		t.Errorf("advanceUsage = %q", advanceUsage)
	}
}
