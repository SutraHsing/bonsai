package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// captureStdout runs f with os.Stdout piped and returns what it printed.
func captureStdout(t *testing.T, f func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	ferr := f()
	w.Close()
	os.Stdout = old
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data), ferr
}

// TestRunInitOutput covers AC 8: the summary names the manifest and the
// output ends with the session-restart /bonsai-start hint.
func TestRunInitOutput(t *testing.T) {
	t.Chdir(t.TempDir())

	out, err := captureStdout(t, func() error { return runInit(nil) })
	if err != nil {
		t.Fatalf("runInit: %v", err)
	}
	if !strings.Contains(out, ".bonsai/assets.json") {
		t.Errorf("output should name the manifest:\n%s", out)
	}
	if !strings.Contains(out, "version "+version) {
		t.Errorf("output should report version %q:\n%s", version, out)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	last := lines[len(lines)-1]
	if !strings.Contains(strings.ToLower(last), "restart") || !strings.Contains(last, "/bonsai-start") {
		t.Errorf("last line %q should be the restart + /bonsai-start hint", last)
	}
}

func TestRunInitRejectsArgs(t *testing.T) {
	if err := runInit([]string{"stray"}); err == nil {
		t.Error("runInit should reject extra arguments")
	}
}

// TestRunInitGuard covers the guard message: a second init is refused with
// a pointer at update.
func TestRunInitGuard(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := run([]string{"init"}); err != nil {
		t.Fatalf("first init: %v", err)
	}
	err := run([]string{"init"})
	if err == nil || !strings.Contains(err.Error(), "bonsai update") {
		t.Errorf("second init = %v, want an error pointing at bonsai update", err)
	}
}

// TestRunUpdateWithoutBaseline covers the no-record error: a fresh project
// is pointed at init.
func TestRunUpdateWithoutBaseline(t *testing.T) {
	t.Chdir(t.TempDir())
	err := run([]string{"update"})
	if err == nil || !strings.Contains(err.Error(), "bonsai init") {
		t.Errorf("update without a baseline = %v, want an error pointing at bonsai init", err)
	}
}

// TestRunUpdateConflictExit covers the exit-code semantics: a conflict
// reports and exits 1 without the bonsai: error prefix, and --force
// afterwards exits 0 clean.
func TestRunUpdateConflictExit(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := run([]string{"init"}); err != nil {
		t.Fatalf("init: %v", err)
	}
	edited := filepath.Join(".agents", "skills", "bonsai-start", "SKILL.md")
	if err := os.WriteFile(edited, []byte("local edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := captureStdout(t, func() error { return run([]string{"update"}) })
	var ec *exitError
	if !errors.As(err, &ec) || ec.code != 1 {
		t.Fatalf("update with a conflict = %v, want exit code 1", err)
	}
	if !strings.Contains(out, "conflict") || !strings.Contains(out, "--force") || !strings.Contains(out, edited) {
		t.Errorf("conflict report should name the file, --force, and the count:\n%s", out)
	}
	if data, err := os.ReadFile(edited); err != nil || string(data) != "local edit\n" {
		t.Errorf("conflicted file = %q (%v), want it kept", data, err)
	}

	if _, err := captureStdout(t, func() error { return run([]string{"update", "--force"}) }); err != nil {
		t.Fatalf("update --force: %v", err)
	}
	data, err := os.ReadFile(edited)
	if err != nil || string(data) == "local edit\n" {
		t.Errorf("forced file = %q (%v), want the embedded content back", data, err)
	}
	if _, err := captureStdout(t, func() error { return run([]string{"update"}) }); err != nil {
		t.Errorf("update after force = %v, want a clean exit", err)
	}
}
