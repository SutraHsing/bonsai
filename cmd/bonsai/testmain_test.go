package main

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points MINIMAX_DATA_DIR at a throwaway directory so tests never
// write MCode custom agents into the real ~/.minimax. Tests that install or
// assert user-level agents still set their own MINIMAX_DATA_DIR through
// isolateMCodeData so they do not depend on this directory or on each other.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "bonsai-cmd-test-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "creating isolated MCode data dir:", err)
		os.Exit(1)
	}
	os.Setenv("MINIMAX_DATA_DIR", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// isolateMCodeData gives the test its own user-level MCode data directory and
// returns it. MAVIS_DATA_DIR is cleared so a value inherited from the host
// cannot leak into the resolution.
func isolateMCodeData(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("MINIMAX_DATA_DIR", dir)
	t.Setenv("MAVIS_DATA_DIR", "")
	return dir
}
