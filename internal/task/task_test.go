package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	root := t.TempDir()
	s := NewStore(root)
	if err := os.MkdirAll(s.tasksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// gateFiles refs point into the store root; make the targets real.
	for _, p := range []string{"docs/anchor.md", "internal/task/task.go"} {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("anchor\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// addTask writes a task directory holding task.json plus the given files.
func addTask(t *testing.T, s *Store, name, status string, files map[string]string) {
	t.Helper()
	if err := os.MkdirAll(s.dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(name, Task{Status: status, Title: "test " + name}); err != nil {
		t.Fatal(err)
	}
	for fn, content := range files {
		if err := os.WriteFile(filepath.Join(s.dir(name), fn), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// gateFiles satisfies the planning→implementing gate: prd and implement each
// hold an inline ref whose file part exists in the store root.
var gateFiles = map[string]string{
	"prd.md":       "# PRD\n{\"ref\": \"docs/anchor.md\"}\n",
	"implement.md": "# Implement\n{\"ref\": \"internal/task/task.go\", \"reason\": \"status constants\"}\n",
}

func TestAdvanceLifecycle(t *testing.T) {
	tests := []struct {
		name string
		from string
		want string
	}{
		{"planning to implementing", StatusPlanning, StatusImplementing},
		{"implementing to reviewing", StatusImplementing, StatusReviewing},
		{"reviewing to finishing", StatusReviewing, StatusFinishing},
		{"finishing to finished", StatusFinishing, StatusFinished},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			files := map[string]string(nil)
			if tt.from == StatusPlanning {
				files = gateFiles
			}
			addTask(t, s, "11-15-"+tt.from, tt.from, files)

			got, err := s.Advance("11-15-" + tt.from)
			if err != nil {
				t.Fatalf("Advance: %v", err)
			}
			if got.Status != tt.want {
				t.Errorf("status = %q, want %q", got.Status, tt.want)
			}
			if reloaded, err := s.Load("11-15-" + tt.from); err != nil || reloaded.Status != tt.want {
				t.Errorf("task.json on disk = %+v (%v), want status %q", reloaded, err, tt.want)
			}
			if tt.want == StatusFinished {
				stamp, err := time.Parse(time.RFC3339, got.FinishedAt)
				if err != nil {
					t.Fatalf("finishedAt %q is not RFC 3339: %v", got.FinishedAt, err)
				}
				if time.Since(stamp) > time.Minute {
					t.Errorf("finishedAt %q is not recent", got.FinishedAt)
				}
			} else if got.FinishedAt != "" {
				t.Errorf("finishedAt = %q, want empty before finished", got.FinishedAt)
			}
		})
	}
}

func TestAdvanceTerminal(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "11-15-done", StatusFinished, nil)

	if _, err := s.Advance("11-15-done"); err == nil {
		t.Fatal("advancing a finished task should fail")
	} else if !strings.Contains(err.Error(), StatusFinished) {
		t.Errorf("error %q should name the terminal status", err)
	}
}

func TestPlanningGate(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		wantErr string // substring expected in the error; empty means pass
	}{
		{
			"missing prd.md",
			map[string]string{"implement.md": "{\"ref\": \"docs/anchor.md\"}\n"},
			"prd.md",
		},
		{
			"missing implement.md",
			map[string]string{"prd.md": "{\"ref\": \"docs/anchor.md\"}\n"},
			"implement.md",
		},
		{
			"no refs in the docs",
			map[string]string{"prd.md": "# PRD\n", "implement.md": "# Implement\n"},
			"no refs",
		},
		{
			"ref path missing from the root",
			map[string]string{
				"prd.md":       "{\"ref\": \"docs/anchor.md\"}\n",
				"implement.md": "{\"ref\": \"docs/gone.md\"}\n",
			},
			"missing ref path docs/gone.md",
		},
		{
			"malformed ref line",
			map[string]string{
				"prd.md":       "{\"ref\": \"docs/anchor.md\"\n",
				"implement.md": "{\"ref\": \"docs/anchor.md\"}\n",
			},
			"prd.md:1",
		},
		{
			"gates satisfied",
			gateFiles,
			"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			addTask(t, s, "11-15-gate", StatusPlanning, tt.files)

			got, err := s.Advance("11-15-gate")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Advance should pass the gate: %v", err)
				}
				if got.Status != StatusImplementing {
					t.Errorf("status = %q, want %q", got.Status, StatusImplementing)
				}
				return
			}
			if err == nil {
				t.Fatalf("Advance should fail, got status %q", got.Status)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %q should mention %q", err, tt.wantErr)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "11-14-foo", StatusImplementing, nil)
	addTask(t, s, "11-15-foo", StatusPlanning, nil)
	addTask(t, s, "11-16-bar", StatusFinished, nil)

	tests := []struct {
		name    string
		arg     string
		want    string
		wantErr string
	}{
		{"full directory name", "11-14-foo", "11-14-foo", ""},
		{"slug suffix", "bar", "11-16-bar", ""},
		{"ambiguous slug", "foo", "", "matches multiple"},
		{"no match", "nope", "", "no task matching"},
		{"empty arg, several unfinished", "", "", "multiple unfinished"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Resolve(tt.arg)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("Resolve(%q) = %q, want error", tt.arg, got)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error %q should mention %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Resolve(%q): %v", tt.arg, err)
			}
			if got != tt.want {
				t.Errorf("Resolve(%q) = %q, want %q", tt.arg, got, tt.want)
			}
		})
	}

	t.Run("empty arg, single unfinished", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "11-15-only", StatusReviewing, nil)
		addTask(t, s, "11-15-done", StatusFinished, nil)
		got, err := s.Resolve("")
		if err != nil {
			t.Fatalf("Resolve(\"\"): %v", err)
		}
		if got != "11-15-only" {
			t.Errorf("Resolve(\"\") = %q, want 11-15-only", got)
		}
	})

	t.Run("ambiguous error lists candidates", func(t *testing.T) {
		_, err := s.Resolve("foo")
		if err == nil || !strings.Contains(err.Error(), "11-14-foo") || !strings.Contains(err.Error(), "11-15-foo") {
			t.Errorf("error %q should list both candidates", err)
		}
	})
}

func TestNew(t *testing.T) {
	s := newTestStore(t)

	name, err := s.New("smoke", "a title")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if want := time.Now().Format("01-02") + "-smoke"; name != want {
		t.Errorf("dir = %q, want %q", name, want)
	}
	data, err := os.ReadFile(s.file(name))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"status":"planning","title":"a title"}`; string(data) != want {
		t.Errorf("task.json = %q, want %q", data, want)
	}
}

func TestListSkipsArchive(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "11-15-live", StatusImplementing, nil)
	addTask(t, s, filepath.Join("archive", "2026-11", "11-01-old"), StatusFinished, nil)

	entries, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(entries) != 1 || entries[0].Dir != "11-15-live" {
		t.Errorf("List = %+v, want only 11-15-live", entries)
	}
}
