package task

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindRootFrom(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".bonsai"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	t.Run("project root", func(t *testing.T) {
		got, err := FindRootFrom(root)
		if err != nil || got != root {
			t.Errorf("FindRootFrom(%q) = %q, %v; want %q", root, got, err, root)
		}
	})

	t.Run("subdirectory", func(t *testing.T) {
		got, err := FindRootFrom(sub)
		if err != nil || got != root {
			t.Errorf("FindRootFrom(%q) = %q, %v; want %q", sub, got, err, root)
		}
	})

	t.Run("relative starting point", func(t *testing.T) {
		t.Chdir(root)
		got, err := FindRootFrom(filepath.Join("a", "b"))
		if err != nil || got != root {
			t.Errorf("FindRootFrom(relative) = %q, %v; want %q", got, err, root)
		}
	})

	t.Run("not in a project", func(t *testing.T) {
		outside := t.TempDir()
		_, err := FindRootFrom(outside)
		if err == nil {
			t.Fatalf("FindRootFrom(%q) succeeded, want an error", outside)
		}
		t.Chdir(root)
		_, again := FindRootFrom(outside)
		if again == nil || again.Error() != err.Error() {
			t.Errorf("error changed with the working directory: %v then %v", err, again)
		}
	})
}

func TestFindRootUsesCwd(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".bonsai"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	got, err := FindRoot()
	if err != nil || got != root {
		t.Errorf("FindRoot() = %q, %v; want %q", got, err, root)
	}
}
