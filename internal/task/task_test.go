package task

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

// gateFiles satisfies the planning→coding gate: prd and implement each
// hold an inline ref whose file part exists in the store root.
var gateFiles = map[string]string{
	"prd.md":       "# PRD\n{\"ref\": \"docs/anchor.md\"}\n",
	"implement.md": "# Implement\n{\"ref\": \"internal/task/task.go\", \"reason\": \"status constants\"}\n",
}

// gitRoot turns root into a git repository on main with one commit — what
// advancing into coding needs, since it records HEAD. Whatever is already
// under root is that commit.
func gitRoot(t *testing.T, root string) {
	t.Helper()
	runGit(t, root, "-c", "init.defaultBranch=main", "init", "-q")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
}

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

func TestAdvanceLifecycle(t *testing.T) {
	tests := []struct {
		name string
		from string
		want string
	}{
		{"planning to coding", StatusPlanning, StatusCoding},
		{"coding to reviewing", StatusCoding, StatusReviewing},
		{"reviewing to finishing", StatusReviewing, StatusFinishing},
		{"finishing to finished", StatusFinishing, StatusFinished},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			files := map[string]string(nil)
			if tt.from == StatusPlanning {
				gitRoot(t, s.root) // entering coding records HEAD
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

// TestPhaseSkillCoversSuccessors pins the hook's routing table: every state
// with a successor has a phase skill to name, finished — no successor — has
// none. bonsai-start's routing is prose in the skill and is not pinned here.
func TestPhaseSkillCoversSuccessors(t *testing.T) {
	want := map[string]string{
		StatusPlanning:  "bonsai-plan",
		StatusCoding:    "bonsai-code",
		StatusReviewing: "bonsai-review",
		StatusFinishing: "bonsai-finish",
	}
	for status := range next {
		if skill, ok := phaseSkill[status]; !ok || skill != want[status] {
			t.Errorf("phaseSkill[%q] = %q, %v; want %q", status, skill, ok, want[status])
		}
	}
	if len(phaseSkill) != len(next) {
		t.Errorf("phaseSkill has %d entries, want the %d states with a successor", len(phaseSkill), len(next))
	}
	if _, ok := phaseSkill[StatusFinished]; ok {
		t.Error("phaseSkill maps finished, which has no phase")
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
			if tt.wantErr == "" {
				gitRoot(t, s.root) // a passing gate goes on to record HEAD
			}
			addTask(t, s, "11-15-gate", StatusPlanning, tt.files)

			got, err := s.Advance("11-15-gate")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Advance should pass the gate: %v", err)
				}
				if got.Status != StatusCoding {
					t.Errorf("status = %q, want %q", got.Status, StatusCoding)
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

// TestAdvanceRecordsBase covers the base and branch recorded as a task enters
// coding: taken from HEAD, left alone by later transitions, the branch empty
// on a detached HEAD — and wherever HEAD cannot be resolved, the gate failing
// with task.json untouched.
func TestAdvanceRecordsBase(t *testing.T) {
	requireGit(t) // each case needs git to resolve — or refuse — HEAD for its own reason
	t.Run("entering coding records HEAD and the branch", func(t *testing.T) {
		s := newTestStore(t)
		gitRoot(t, s.root)
		addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)

		got, err := s.Advance("12-20-demo")
		if err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if want := runGit(t, s.root, "rev-parse", "HEAD"); got.Base != want {
			t.Errorf("base = %q, want HEAD %q", got.Base, want)
		}
		if got.Branch != "main" {
			t.Errorf("branch = %q, want main", got.Branch)
		}
		if reloaded, err := s.Load("12-20-demo"); err != nil || reloaded != got {
			t.Errorf("task.json on disk = %+v (%v), want %+v", reloaded, err, got)
		}
	})

	t.Run("later transitions leave base and branch alone", func(t *testing.T) {
		s := newTestStore(t)
		gitRoot(t, s.root)
		addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)
		first, err := s.Advance("12-20-demo")
		if err != nil {
			t.Fatalf("Advance into coding: %v", err)
		}
		for _, status := range []string{StatusReviewing, StatusFinishing, StatusFinished} {
			got, err := s.Advance("12-20-demo")
			if err != nil {
				t.Fatalf("Advance to %s: %v", status, err)
			}
			if got.Base != first.Base || got.Branch != first.Branch {
				t.Errorf("at %s: base/branch = %q/%q, want %q/%q", status, got.Base, got.Branch, first.Base, first.Branch)
			}
		}
	})

	t.Run("detached HEAD records the base only", func(t *testing.T) {
		s := newTestStore(t)
		gitRoot(t, s.root)
		runGit(t, s.root, "checkout", "-q", "--detach")
		addTask(t, s, "12-20-loose", StatusPlanning, gateFiles)

		got, err := s.Advance("12-20-loose")
		if err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if want := runGit(t, s.root, "rev-parse", "HEAD"); got.Base != want || got.Branch != "" {
			t.Errorf("base/branch = %q/%q, want %q and none", got.Base, got.Branch, want)
		}
		data, err := os.ReadFile(s.file("12-20-loose"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), `"branch"`) {
			t.Errorf("task.json records a branch on a detached HEAD:\n%s", data)
		}
	})

	// Each case leaves HEAD unresolvable for its own reason; the gate must
	// fail naming it and write nothing.
	tests := []struct {
		name       string
		setup      func(t *testing.T, root string)
		wantReason string
	}{
		{"outside a git repository", func(*testing.T, string) {}, "not a git repository"},
		{"repository without commits", func(t *testing.T, root string) {
			runGit(t, root, "-c", "init.defaultBranch=main", "init", "-q")
		}, "no commits yet"},
		{"git not on PATH", func(t *testing.T, root string) {
			gitRoot(t, root)
			t.Setenv("PATH", t.TempDir()) // an empty directory: git is on no path
		}, "git not found on PATH"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			tt.setup(t, s.root)
			addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)
			before, err := os.ReadFile(s.file("12-20-demo"))
			if err != nil {
				t.Fatal(err)
			}

			_, err = s.Advance("12-20-demo")
			if err == nil || !strings.Contains(err.Error(), "cannot resolve HEAD") || !strings.Contains(err.Error(), tt.wantReason) {
				t.Fatalf("Advance = %v, want a cannot resolve HEAD error naming %q", err, tt.wantReason)
			}
			after, err := os.ReadFile(s.file("12-20-demo"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(after, before) {
				t.Errorf("task.json changed under a failed gate:\n%s", after)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "11-14-foo", StatusCoding, nil)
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
	if want := "{\n  \"status\": \"planning\",\n  \"title\": \"a title\"\n}\n"; string(data) != want {
		t.Errorf("task.json = %q, want %q", data, want)
	}
}

func TestListSkipsArchive(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "11-15-live", StatusCoding, nil)
	addTask(t, s, filepath.Join("archive", "2026-11", "11-01-old"), StatusFinished, nil)

	entries, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(entries) != 1 || entries[0].Dir != "11-15-live" {
		t.Errorf("List = %+v, want only 11-15-live", entries)
	}
}
