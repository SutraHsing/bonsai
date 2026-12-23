package task

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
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
	"prd.md":       "# PRD\n\n```ref\n{\"ref\": \"docs/anchor.md\"}\n```\n",
	"implement.md": "# Implement\n\n```ref\n{\"ref\": \"internal/task/task.go\", \"reason\": \"status constants\"}\n```\n",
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

			got, err := s.Advance("11-15-"+tt.from, "")
			if err != nil {
				t.Fatalf("Advance: %v", err)
			}
			if got.Status != tt.want {
				t.Errorf("status = %q, want %q", got.Status, tt.want)
			}
			var reloaded Task
			var loadErr error
			if tt.want == StatusFinished {
				var data []byte
				data, loadErr = os.ReadFile(filepath.Join(s.tasksDir, "archive", got.FinishedAt[:7], "11-15-"+tt.from, "task.json"))
				if loadErr == nil {
					loadErr = json.Unmarshal(data, &reloaded)
				}
			} else {
				reloaded, loadErr = s.Load("11-15-" + tt.from)
			}
			if loadErr != nil || reloaded.Status != tt.want {
				t.Errorf("task.json on disk = %+v (%v), want status %q", reloaded, loadErr, tt.want)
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

// TestAdvanceArchivesTask covers finishing→finished: the active directory is
// gone, the task — docs verbatim, task.json finished with the returned
// finishedAt — sits under .bonsai/tasks/archive/<YYYY-MM>/, and the archived
// task is no longer found by Load, Resolve or List.
func TestAdvanceArchivesTask(t *testing.T) {
	s := newTestStore(t)
	docs := map[string]string{
		"prd.md":       "# PRD\n",
		"implement.md": "# Implement\n",
	}
	addTask(t, s, "12-20-demo", StatusFinishing, docs)

	got, err := s.Advance("12-20-demo", "")
	if err != nil {
		t.Fatalf("Advance: %v", err)
	}
	if got.Status != StatusFinished {
		t.Errorf("status = %q, want %q", got.Status, StatusFinished)
	}
	if _, err := os.Lstat(s.dir("12-20-demo")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("active directory still there: lstat err = %v", err)
	}
	if _, err := time.Parse("2006-01", got.FinishedAt[:7]); err != nil {
		t.Errorf("finishedAt[:7] %q is not a month: %v", got.FinishedAt[:7], err)
	}
	archive := filepath.Join(s.tasksDir, "archive", got.FinishedAt[:7], "12-20-demo")
	for fn, content := range docs {
		data, err := os.ReadFile(filepath.Join(archive, fn))
		if err != nil {
			t.Fatalf("reading archived %s: %v", fn, err)
		}
		if string(data) != content {
			t.Errorf("archived %s = %q, want %q", fn, data, content)
		}
	}
	data, err := os.ReadFile(filepath.Join(archive, "task.json"))
	if err != nil {
		t.Fatalf("reading archived task.json: %v", err)
	}
	var archived Task
	if err := json.Unmarshal(data, &archived); err != nil {
		t.Fatalf("archived task.json: %v", err)
	}
	if archived.Status != StatusFinished || archived.FinishedAt != got.FinishedAt {
		t.Errorf("archived task.json = %+v, want finished with finishedAt %q", archived, got.FinishedAt)
	}
	if _, err := s.Load("12-20-demo"); err == nil {
		t.Error("Load still finds the archived task")
	}
	if _, err := s.Resolve("demo"); err == nil {
		t.Error("Resolve still finds the archived task")
	}
	entries, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, e := range entries {
		if e.Dir == "12-20-demo" {
			t.Errorf("List still includes the archived task %q", e.Dir)
		}
	}
}

// TestAdvanceArchiveRefusals covers the ways the archive refuses before
// moving: a destination that exists as a directory, a file, or a dangling
// symlink, and a month path blocked by a plain file. Each leaves task.json
// byte-identical, the task finishing, the binding in place, and whatever
// stood at the destination untouched.
func TestAdvanceArchiveRefusals(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T, dest string)
		wantErr string
		check   func(t *testing.T, dest string)
	}{
		{
			name: "destination is a directory",
			setup: func(t *testing.T, dest string) {
				if err := os.MkdirAll(dest, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dest, "keep.txt"), []byte("keep\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: "archive destination already exists",
			check: func(t *testing.T, dest string) {
				if data, err := os.ReadFile(filepath.Join(dest, "keep.txt")); err != nil || string(data) != "keep\n" {
					t.Errorf("destination directory changed: %q, %v", data, err)
				}
			},
		},
		{
			name: "destination is a file",
			setup: func(t *testing.T, dest string) {
				if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(dest, []byte("keep\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: "archive destination already exists",
			check: func(t *testing.T, dest string) {
				if data, err := os.ReadFile(dest); err != nil || string(data) != "keep\n" {
					t.Errorf("destination file changed: %q, %v", data, err)
				}
			},
		},
		{
			name: "destination is a dangling symlink",
			setup: func(t *testing.T, dest string) {
				if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(t.TempDir(), "missing"), dest); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: "archive destination already exists",
			check: func(t *testing.T, dest string) {
				fi, err := os.Lstat(dest)
				if err != nil || fi.Mode()&os.ModeSymlink == 0 {
					t.Errorf("destination symlink gone: %v, %v", fi, err)
				}
				if target, err := os.Readlink(dest); err != nil || !strings.HasSuffix(target, "missing") {
					t.Errorf("destination symlink target = %q, %v; want the original", target, err)
				}
			},
		},
		{
			name: "month path is a file",
			setup: func(t *testing.T, dest string) {
				monthPath := filepath.Dir(dest)
				if err := os.MkdirAll(filepath.Dir(monthPath), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(monthPath, []byte("blocked\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: "creating archive directory",
			check: func(t *testing.T, dest string) {
				monthPath := filepath.Dir(dest)
				if data, err := os.ReadFile(monthPath); err != nil || string(data) != "blocked\n" {
					t.Errorf("month path file changed: %q, %v", data, err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			addTask(t, s, "12-20-demo", StatusFinishing, nil)
			if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
				t.Fatalf("Bind: %v", err)
			}
			dest := filepath.Join(s.tasksDir, "archive", time.Now().Format("2006-01"), "12-20-demo")
			tt.setup(t, dest)
			before := readTaskJSON(t, s, "12-20-demo")

			_, err := s.Advance("12-20-demo", "")
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Advance = %v, want an error naming %q", err, tt.wantErr)
			}
			if want := "task 12-20-demo: finishing -> finished: "; !strings.Contains(err.Error(), want) {
				t.Errorf("error %q should start with %q", err, want)
			}
			if after := readTaskJSON(t, s, "12-20-demo"); !bytes.Equal(after, before) {
				t.Errorf("task.json changed under a refused archive:\n%s", after)
			}
			if got, err := s.Load("12-20-demo"); err != nil || got.Status != StatusFinishing {
				t.Errorf("Load = %+v, %v; want finishing", got, err)
			}
			if got, err := s.LookupBinding(platformZCode, "sess_a"); err != nil || got != "12-20-demo" {
				t.Errorf("binding = %q, %v; want 12-20-demo", got, err)
			}
			tt.check(t, dest)
		})
	}
}

// TestAdvanceArchiveRenameFailureRestores covers a rename that fails after
// task.json was written: the original bytes come back, the task stays
// finishing in its active directory, and the session binding is kept.
func TestAdvanceArchiveRenameFailureRestores(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "12-20-demo", StatusFinishing, nil)
	if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	archive := filepath.Join(s.tasksDir, "archive", time.Now().Format("2006-01"))
	if err := os.MkdirAll(archive, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(archive, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(archive, 0o755) })
	probe := filepath.Join(archive, ".probe")
	if err := os.WriteFile(probe, []byte("x"), 0o644); err == nil {
		os.Remove(probe)
		t.Skip("archive directory is writable (running as root?)")
	}
	before := readTaskJSON(t, s, "12-20-demo")

	_, err := s.Advance("12-20-demo", "")
	if err == nil || !strings.Contains(err.Error(), "moving task directory") {
		t.Fatalf("Advance = %v, want a moving task directory error", err)
	}
	if got, err := s.Load("12-20-demo"); err != nil || got.Status != StatusFinishing {
		t.Errorf("Load = %+v, %v; want finishing in the active directory", got, err)
	}
	if after := readTaskJSON(t, s, "12-20-demo"); !bytes.Equal(after, before) {
		t.Errorf("task.json changed after a failed move:\n%s", after)
	}
	if got, err := s.LookupBinding(platformZCode, "sess_a"); err != nil || got != "12-20-demo" {
		t.Errorf("binding = %q, %v; want 12-20-demo", got, err)
	}
}

func TestAdvanceTerminal(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "11-15-done", StatusFinished, nil)

	if _, err := s.Advance("11-15-done", ""); err == nil {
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
	for status := range maps.Keys(next) {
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
			map[string]string{"implement.md": "```ref\n{\"ref\": \"docs/anchor.md\"}\n```\n"},
			"prd.md",
		},
		{
			"missing implement.md",
			map[string]string{"prd.md": "```ref\n{\"ref\": \"docs/anchor.md\"}\n```\n"},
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
				"prd.md":       "```ref\n{\"ref\": \"docs/anchor.md\"}\n```\n",
				"implement.md": "```ref\n{\"ref\": \"docs/gone.md\"}\n```\n",
			},
			"missing ref path docs/gone.md",
		},
		{
			"malformed ref line",
			map[string]string{
				"prd.md":       "# PRD\n```ref\n{\"ref\": \"docs/anchor.md\"\n```\n",
				"implement.md": "```ref\n{\"ref\": \"docs/anchor.md\"}\n```\n",
			},
			"prd.md:3",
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

			got, err := s.Advance("11-15-gate", "")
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

		got, err := s.Advance("12-20-demo", "")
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
		first, err := s.Advance("12-20-demo", "")
		if err != nil {
			t.Fatalf("Advance into coding: %v", err)
		}
		for _, status := range []string{StatusReviewing, StatusFinishing, StatusFinished} {
			got, err := s.Advance("12-20-demo", "")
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

		got, err := s.Advance("12-20-loose", "")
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

			_, err = s.Advance("12-20-demo", "")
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

// worktreeDir is a task's worktree where the convention puts it: beside the
// repository at root, under root's own directory name.
func worktreeDir(root, name string) string {
	return filepath.Join(root, "..", filepath.Base(root)+"-worktrees", name)
}

// worktreeRecorded is worktreeDir as task.json records it: relative to root.
func worktreeRecorded(root, name string) string {
	return "../" + filepath.Base(root) + "-worktrees/" + name
}

// worktreeStore is a test store whose root is a git repository holding one
// linked worktree, on the branch name cut from main, and hands back the
// store, the worktree's path, and the form task.json should record it in.
func worktreeStore(t *testing.T, name string) (s *Store, wt, recorded string) {
	t.Helper()
	s = newTestStore(t)
	gitRoot(t, s.root)
	wt = worktreeDir(s.root, name)
	runGit(t, s.root, "worktree", "add", "-q", "-b", name, wt, "main")
	return s, wt, worktreeRecorded(s.root, name)
}

// readTaskJSON is the task's task.json as on disk, for before-and-after
// comparisons.
func readTaskJSON(t *testing.T, s *Store, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(s.file(name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestAdvanceRecordsWorktree covers the worktree recorded as a task enters
// coding: a linked worktree passes the check, is recorded relative to the
// project root, and supplies the base and branch — handed over by absolute
// path, by a relative path from below the root, or through a symlink; the
// option left out records no worktree at all; and the later transitions
// leave the record alone.
func TestAdvanceRecordsWorktree(t *testing.T) {
	requireGit(t)

	t.Run("without the option nothing is recorded", func(t *testing.T) {
		s, _, _ := worktreeStore(t, "12-20-demo")
		addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)

		got, err := s.Advance("12-20-demo", "")
		if err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if got.Worktree != "" || got.Branch != "main" {
			t.Errorf("worktree/branch = %q/%q, want none and main", got.Worktree, got.Branch)
		}
		if data := readTaskJSON(t, s, "12-20-demo"); strings.Contains(string(data), `"worktree"`) {
			t.Errorf("task.json carries a worktree key:\n%s", data)
		}
	})

	t.Run("a linked worktree is recorded relative to the project root", func(t *testing.T) {
		s, wt, recorded := worktreeStore(t, "12-20-demo")
		// A commit of its own moves the worktree's HEAD off the checkout's, so
		// a base read in the wrong directory shows.
		if err := os.WriteFile(filepath.Join(wt, "code.txt"), []byte("code\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit(t, wt, "add", "code.txt")
		runGit(t, wt, "commit", "-q", "-m", "feat: code")
		head := runGit(t, wt, "rev-parse", "HEAD")
		addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)

		got, err := s.Advance("12-20-demo", wt)
		if err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if got.Base != head || got.Branch != "12-20-demo" {
			t.Errorf("base/branch = %q/%q, want the worktree's HEAD %s and branch", got.Base, got.Branch, head)
		}
		if got.Worktree != recorded {
			t.Errorf("worktree = %q, want %q", got.Worktree, recorded)
		}
		if reloaded, err := s.Load("12-20-demo"); err != nil || reloaded != got {
			t.Errorf("task.json on disk = %+v (%v), want %+v", reloaded, err, got)
		}
	})

	t.Run("a relative path from a subdirectory of the project root", func(t *testing.T) {
		s, _, recorded := worktreeStore(t, "12-20-demo")
		addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)
		t.Chdir(filepath.Join(s.root, "internal")) // bonsai runs from below the root too

		got, err := s.Advance("12-20-demo", "../../"+strings.TrimPrefix(recorded, "../"))
		if err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if got.Worktree != recorded {
			t.Errorf("worktree = %q, want %q", got.Worktree, recorded)
		}
	})

	t.Run("a symlink to the worktree is the worktree", func(t *testing.T) {
		s, wt, _ := worktreeStore(t, "12-20-demo")
		link := filepath.Join(s.root, "..", "demo-link")
		if err := os.Symlink(wt, link); err != nil {
			t.Fatal(err)
		}
		addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)

		got, err := s.Advance("12-20-demo", link)
		if err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if want := "../demo-link"; got.Worktree != want {
			t.Errorf("worktree = %q, want the path given, %q", got.Worktree, want)
		}
	})

	t.Run("a detached HEAD in the worktree records the base and the worktree only", func(t *testing.T) {
		s := newTestStore(t)
		gitRoot(t, s.root)
		wt := worktreeDir(s.root, "12-20-loose")
		runGit(t, s.root, "worktree", "add", "-q", "--detach", wt, "main")
		addTask(t, s, "12-20-loose", StatusPlanning, gateFiles)

		got, err := s.Advance("12-20-loose", wt)
		if err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if want := runGit(t, wt, "rev-parse", "HEAD"); got.Base != want || got.Branch != "" || got.Worktree != worktreeRecorded(s.root, "12-20-loose") {
			t.Errorf("base/branch/worktree = %q/%q/%q, want %s, none and %q", got.Base, got.Branch, got.Worktree, want, worktreeRecorded(s.root, "12-20-loose"))
		}
		if data := readTaskJSON(t, s, "12-20-loose"); strings.Contains(string(data), `"branch"`) {
			t.Errorf("task.json records a branch on a detached HEAD:\n%s", data)
		}
	})

	t.Run("later transitions leave the worktree alone", func(t *testing.T) {
		s, wt, recorded := worktreeStore(t, "12-20-demo")
		addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)
		first, err := s.Advance("12-20-demo", wt)
		if err != nil {
			t.Fatalf("Advance into coding: %v", err)
		}
		for _, status := range []string{StatusReviewing, StatusFinishing, StatusFinished} {
			got, err := s.Advance("12-20-demo", "")
			if err != nil {
				t.Fatalf("Advance to %s: %v", status, err)
			}
			if got.Base != first.Base || got.Branch != first.Branch || got.Worktree != recorded {
				t.Errorf("at %s: base/branch/worktree = %q/%q/%q, want %q/%q/%q", status, got.Base, got.Branch, got.Worktree, first.Base, first.Branch, recorded)
			}
		}
	})
}

// TestAdvanceRefusesWorktree covers the no side of --worktree: a path that is
// not a linked worktree of the project's repository fails the gate naming
// which kind it is, the planning gate still comes first, the option is
// refused once the task has left planning — and in every case task.json is
// left as it was.
func TestAdvanceRefusesWorktree(t *testing.T) {
	requireGit(t)

	t.Run("paths that are no linked worktree of this repository", func(t *testing.T) {
		s, wt, _ := worktreeStore(t, "12-20-demo")
		if err := os.MkdirAll(filepath.Join(wt, "docs"), 0o755); err != nil {
			t.Fatal(err)
		}
		theirs := t.TempDir()
		if err := os.WriteFile(filepath.Join(theirs, "README.md"), []byte("theirs\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitRoot(t, theirs)
		theirWorktree := worktreeDir(theirs, "theirs")
		runGit(t, theirs, "worktree", "add", "-q", "-b", "theirs", theirWorktree, "main")

		for _, tt := range []struct {
			name string
			path string
			want string
		}{
			{"the main checkout", s.root, "that is the main checkout"},
			{"a plain directory in the repository", s.dir("12-20-demo"), "not a linked worktree"},
			{"a subdirectory of the worktree", filepath.Join(wt, "docs"), "not a linked worktree"},
			{"a linked worktree of another repository", theirWorktree, "not a linked worktree"},
			{"a path that does not exist", filepath.Join(s.root, "..", "missing"), "not a directory"},
			{"a file", filepath.Join(s.root, "docs", "anchor.md"), "not a directory"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)
				before := readTaskJSON(t, s, "12-20-demo")

				_, err := s.Advance("12-20-demo", tt.path)
				if want := "planning -> coding gate failed: --worktree " + tt.path + ": " + tt.want; err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("Advance = %v, want an error containing %q", err, want)
				}
				if after := readTaskJSON(t, s, "12-20-demo"); !bytes.Equal(after, before) {
					t.Errorf("task.json changed under a refused advance:\n%s", after)
				}
			})
		}
	})

	t.Run("the planning gate is checked before the worktree", func(t *testing.T) {
		s, _, _ := worktreeStore(t, "12-20-demo")
		addTask(t, s, "12-20-demo", StatusPlanning, nil) // no gate files
		before := readTaskJSON(t, s, "12-20-demo")

		_, err := s.Advance("12-20-demo", filepath.Join(s.root, "..", "missing"))
		if err == nil || !strings.Contains(err.Error(), "gate failed: missing prd.md") || strings.Contains(err.Error(), "--worktree") {
			t.Fatalf("Advance = %v, want the planning gate failing before the worktree is looked at", err)
		}
		if after := readTaskJSON(t, s, "12-20-demo"); !bytes.Equal(after, before) {
			t.Errorf("task.json changed under a failed gate:\n%s", after)
		}
	})

	t.Run("the option is refused once the task has left planning", func(t *testing.T) {
		for _, status := range []string{StatusCoding, StatusReviewing, StatusFinishing} {
			t.Run(status, func(t *testing.T) {
				s, wt, _ := worktreeStore(t, "12-20-demo")
				addTask(t, s, "12-20-demo", status, nil)
				before := readTaskJSON(t, s, "12-20-demo")

				_, err := s.Advance("12-20-demo", wt)
				if err == nil || !strings.Contains(err.Error(), "--worktree is recorded only as a task enters coding, not from "+status) {
					t.Fatalf("Advance = %v, want the error naming %s as the status it was given from", err, status)
				}
				if after := readTaskJSON(t, s, "12-20-demo"); !bytes.Equal(after, before) {
					t.Errorf("task.json changed under a refused advance:\n%s", after)
				}
			})
		}
	})

	t.Run("a finished task still reports it is finished", func(t *testing.T) {
		s, wt, _ := worktreeStore(t, "12-20-demo")
		addTask(t, s, "12-20-demo", StatusFinished, nil)
		before := readTaskJSON(t, s, "12-20-demo")

		if _, err := s.Advance("12-20-demo", wt); err == nil || !strings.Contains(err.Error(), `cannot advance from "finished"`) {
			t.Fatalf("Advance = %v, want the terminal status named", err)
		}
		if after := readTaskJSON(t, s, "12-20-demo"); !bytes.Equal(after, before) {
			t.Errorf("task.json changed under a refused advance:\n%s", after)
		}
	})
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
