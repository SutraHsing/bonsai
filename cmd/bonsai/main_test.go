package main

import (
	"io"
	"os"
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
