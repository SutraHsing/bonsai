package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/SutraHsing/bonsai/internal/assets"
)

// sessionVars are the harness's session variables, which go test inherits
// inside an OpenCode, ZCode, Claude Code, or MCode session — plus the project
// anchors, which would otherwise steer the hook to the enclosing project; every "no
// session" or "no project root" assertion clears them all first. MCode's Bash
// shell carries MCODE_APP_SCHEME and its hook subprocess MINIMAX_HOOKS_DIR and
// MINIMAX_PROJECT_DIR; leaving them set would send the old tests into the
// plain-text output and mcode-prefix branches and fail them. OpenCode's shell
// tool sets OPENCODE and OPENCODE_SESSION_ID on every command it runs, go
// test among them, and they are read before any other harness's: left set,
// every "no session" test would find the session running the tests.
var sessionVars = []string{
	"OPENCODE", "OPENCODE_SESSION_ID",
	"ZCODE_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDE_CODE_SESSION_ID", "CLAUDECODE",
	"MCODE_APP_SCHEME", "MINIMAX_HOOKS_DIR", "MINIMAX_PROJECT_DIR",
	"CLAUDE_PROJECT_DIR",
}

// noSession empties the session variables and the project anchors for the test.
func noSession(t *testing.T) {
	t.Helper()
	for _, key := range sessionVars {
		t.Setenv(key, "")
	}
}

// captureOutput runs f with os.Stdout and os.Stderr piped and returns what
// each printed.
func captureOutput(t *testing.T, f func() error) (stdout, stderr string, err error) {
	t.Helper()
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outW, errW
	err = f()
	outW.Close()
	errW.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	out, _ := io.ReadAll(outR)
	errOut, _ := io.ReadAll(errR)
	return string(out), string(errOut), err
}

// chdirProject makes a bare bonsai project in a fresh directory and moves
// into it: .bonsai/tasks exists and nothing else does. go test runs inside
// this repository, whose own .bonsai/ FindRoot would otherwise find.
func chdirProject(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join(".bonsai", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// newTask opens a task through the CLI and returns its directory name.
func newTask(t *testing.T, slug, title string) string {
	t.Helper()
	out, err := captureStdout(t, func() error { return run([]string{"task", "new", slug, title}) })
	if err != nil {
		t.Fatalf("task new %s: %v", slug, err)
	}
	return filepath.Base(strings.TrimSpace(out))
}

// bindTask runs `bonsai task bind` with args — the options, then the task —
// and fails unless it prints want.
func bindTask(t *testing.T, want string, args ...string) {
	t.Helper()
	out, err := captureStdout(t, func() error {
		return run(append([]string{"task", "bind"}, args...))
	})
	if err != nil || out != want {
		t.Fatalf("bind %q = %q, %v; want %q", args, out, err, want)
	}
}

const hookInput = `{"session_id":"sess_a","hook_event_name":"SessionStart"}`

// hookJSON is the hook's stdout for a line, spelled out rather than built
// with the type: the keys are the contract with the harness.
func hookJSON(line string) string {
	return `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"` + line + `"}}` + "\n"
}

// hookLine runs the SessionStart hook with stdin piped — the way run does
// once it has dispatched — checks that whatever it printed is its JSON, and
// returns the line ("" when it kept silent). err is what run returns: nil is
// exit 0.
func hookLine(t *testing.T, stdin string, args ...string) (line, stderr string, err error) {
	t.Helper()
	var stdout string
	stdout, stderr, err = captureOutput(t, func() error {
		return runSessionStartHook(args, strings.NewReader(stdin))
	})
	if stdout == "" {
		return "", stderr, err
	}
	var out sessionStartOutput
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("hook stdout is not its JSON: %v\n%q", err, stdout)
	}
	if out.HookSpecificOutput.HookEventName != "SessionStart" {
		t.Errorf("hookEventName = %q, want SessionStart", out.HookSpecificOutput.HookEventName)
	}
	return out.HookSpecificOutput.AdditionalContext, stderr, err
}

// withStdin runs the SessionStart hook, with no arguments, over a piped
// stdin — for the tests that want its raw stdout and stderr.
func withStdin(stdin io.Reader) func() error {
	return func() error { return runSessionStartHook(nil, stdin) }
}

// TestHookSessionStartStdin pins the hook's contract on its home ground: the
// id from stdin, strict JSON on stdout and nothing else, the bound line once
// the session is bound.
func TestHookSessionStartStdin(t *testing.T) {
	noSession(t)
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")

	stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(hookInput)))
	if err != nil || stderr != "" {
		t.Fatalf("hook = %v, stderr %q; want exit 0 and nothing on stderr", err, stderr)
	}
	if want := hookJSON("[bonsai] no session task · 1 unfinished · ask whether to start a task to track this work → /bonsai-start"); stdout != want {
		t.Errorf("hook stdout = %q\nwant %q", stdout, want)
	}

	bindTask(t, dir+" -> session sess_a\n", "--session", "sess_a", "demo")
	stdout, stderr, err = captureOutput(t, withStdin(strings.NewReader(hookInput)))
	if err != nil || stderr != "" {
		t.Fatalf("bound hook = %v, stderr %q; want exit 0 and nothing on stderr", err, stderr)
	}
	if want := hookJSON("[bonsai] session task: " + dir + " (planning) → bonsai-plan"); stdout != want {
		t.Errorf("bound hook stdout = %q\nwant %q", stdout, want)
	}
}

// TestHookSessionStartOutsideProject: no .bonsai/ above, nothing to say —
// with or without a session id, and nothing on stderr either.
func TestHookSessionStartOutsideProject(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tt := range []struct {
		name  string
		env   map[string]string
		stdin string
	}{
		{"no session", nil, ""},
		{"stdin id", nil, hookInput},
		{"environment id", map[string]string{"ZCODE_SESSION_ID": "sess_a"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			noSession(t)
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(tt.stdin)))
			if err != nil || stdout != "" || stderr != "" {
				t.Errorf("hook = %q, %q, %v; want silence and exit 0", stdout, stderr, err)
			}
		})
	}
}

// TestHookSessionStartNoSession: no valid id from any source is no session —
// silent, exit 0 — however a project's tasks might otherwise be worth a line.
func TestHookSessionStartNoSession(t *testing.T) {
	noSession(t)
	chdirProject(t)
	newTask(t, "demo", "Demo")

	for _, tt := range []struct {
		name  string
		stdin string
		args  []string
	}{
		{"empty stdin", "", nil},
		{"malformed stdin", "{not json", nil},
		{"stdin without an id", `{"hook_event_name":"SessionStart"}`, nil},
		{"stdin id off the whitelist", `{"session_id":"../x"}`, nil},
		{"flag id off the whitelist", "", []string{"--session", "a/b"}},
		{"empty flag id", "", []string{"--session", ""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			line, stderr, err := hookLine(t, tt.stdin, tt.args...)
			if err != nil || line != "" || stderr != "" {
				t.Errorf("hook = %q, %q, %v; want silence and exit 0", line, stderr, err)
			}
		})
	}
}

// TestHookSessionStartSources covers the order of the id's sources and the
// prefix rule: stdin first, then the environment, then --session; an invalid
// source steps aside for the next; the environment's platform prefixes the
// lookup only for the environment's own id.
func TestHookSessionStartSources(t *testing.T) {
	noSession(t)
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")
	want := "[bonsai] session task: " + dir + " (planning) → bonsai-plan"

	// Bound under ZCode's id: the record is zcode-sess_a.json.
	t.Setenv("ZCODE_SESSION_ID", "sess_a")
	bindTask(t, dir+" -> session sess_a\n", "demo")
	for _, tt := range []struct{ name, stdin string }{
		{"stdin names the environment's id", hookInput},
		{"stdin id invalid: the environment's is used", `{"session_id":"../x"}`},
		{"stdin without an id: the environment's is used", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if line, stderr, err := hookLine(t, tt.stdin); err != nil || stderr != "" || line != want {
				t.Errorf("hook = %q, %q, %v; want %q", line, stderr, err, want)
			}
		})
	}

	// A Claude Code nested in the ZCode session: stdin names sess_a while the
	// environment, read harness first, says sess_c. The stdin id wins and
	// carries no prefix — so the record is found under a candidate name.
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess_c")
	if line, stderr, err := hookLine(t, hookInput); err != nil || stderr != "" || line != want {
		t.Errorf("nested: hook = %q, %q, %v; want %q", line, stderr, err, want)
	}

	// --session alone, bound by slug with the id from the flag: no prefix.
	noSession(t)
	bindTask(t, dir+" -> session sess_b\n", "--session", "sess_b", "demo")
	for _, tt := range []struct {
		name  string
		stdin string
		args  []string
	}{
		{"id from --session", "", []string{"--session", "sess_b"}},
		{"id from stdin", `{"session_id":"sess_b"}`, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if line, stderr, err := hookLine(t, tt.stdin, tt.args...); err != nil || stderr != "" || line != want {
				t.Errorf("hook = %q, %q, %v; want %q", line, stderr, err, want)
			}
		})
	}
}

// TestHookSessionStartAnchorWhenNothingToSay: a session with no unfinished
// task to name — none at all, or bound to one that just finished — hears the
// line ask whether to start a task, without a count.
func TestHookSessionStartAnchorWhenNothingToSay(t *testing.T) {
	noSession(t)
	t.Setenv("ZCODE_SESSION_ID", "sess_a")
	chdirProject(t)
	anchor := "[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start"

	if line, stderr, err := hookLine(t, ""); err != nil || stderr != "" || line != anchor {
		t.Errorf("no tasks: hook = %q, %q, %v; want %q", line, stderr, err, anchor)
	}
	dir := newTask(t, "demo", "Demo")
	bindTask(t, dir+" -> session sess_a\n", "demo")
	taskJSON := filepath.Join(".bonsai", "tasks", dir, "task.json")
	if err := os.WriteFile(taskJSON, []byte("{\n  \"status\": \"finished\",\n  \"title\": \"Demo\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if line, stderr, err := hookLine(t, ""); err != nil || stderr != "" || line != anchor {
		t.Errorf("finished task: hook = %q, %q, %v; want %q", line, stderr, err, anchor)
	}
}

// TestHookSessionStartBadArgs: a usage error is a person typing in a
// terminal — it takes the regular path, a non-zero exit and nothing on
// stdout. The usage travels in the error for the argument mistakes and on
// stderr for a flag mistake, which is where main prints it either way.
func TestHookSessionStartBadArgs(t *testing.T) {
	chdirProject(t)
	for _, args := range [][]string{
		{"hook"},
		{"hook", "bogus"},
		{"hook", "session-start", "stray"},
		{"hook", "session-start", "--bogus"},
	} {
		stdout, stderr, err := captureOutput(t, func() error { return run(args) })
		if err == nil {
			t.Errorf("run(%q) exited 0, want a usage error", args)
		}
		if stdout != "" {
			t.Errorf("run(%q) printed %q on stdout, want it empty", args, stdout)
		}
		if reported := err.Error() + stderr; !strings.Contains(reported, "usage: bonsai hook") {
			t.Errorf("run(%q) reported %q, want the usage", args, reported)
		}
	}
}

// TestHookSessionStartInternalError: what goes wrong inside the hook is
// reported on stdout — the hook's JSON, carrying the error line for the agent
// to pass on — with nothing on stderr, and the hook still exits 0. A broken
// task.json here, which the unfinished count stumbles over. The error goes in
// as the CLI reports it, neither wrapped nor truncated, so the line is matched
// by its ends.
func TestHookSessionStartInternalError(t *testing.T) {
	noSession(t)
	chdirProject(t)
	broken := filepath.Join(".bonsai", "tasks", "12-20-broken", "task.json")
	if err := os.MkdirAll(filepath.Dir(broken), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(broken, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	line, stderr, err := hookLine(t, hookInput)
	if err != nil {
		t.Fatalf("hook exited non-zero (%v); a hook never makes the session start worse", err)
	}
	if stderr != "" {
		t.Errorf("hook printed %q on stderr, want nothing: the error travels on stdout", stderr)
	}
	if !strings.HasPrefix(line, "[bonsai] hook error: ") || !strings.Contains(line, "task.json") || !strings.HasSuffix(line, " · tell the user") {
		t.Errorf("hook line = %q, want the error line naming the error and the file", line)
	}
}

// TestBindWritesRecord covers the happy path: the environment's id names the
// record, the task is resolved by slug, and the record holds the directory.
func TestBindWritesRecord(t *testing.T) {
	noSession(t)
	t.Setenv("ZCODE_SESSION_ID", "sess_a")
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")

	bindTask(t, dir+" -> session sess_a\n", "demo")
	data, err := os.ReadFile(filepath.Join(".bonsai", ".runtime", "sessions", "zcode-sess_a.json"))
	if err != nil {
		t.Fatalf("reading the record: %v", err)
	}
	if want := "{\n  \"task\": \"" + dir + "\"\n}\n"; string(data) != want {
		t.Errorf("record = %q, want %q", data, want)
	}
	if data, err := os.ReadFile(filepath.Join(".bonsai", ".runtime", ".gitignore")); err != nil || string(data) != "*\n" {
		t.Errorf(".bonsai/.runtime/.gitignore = %q (%v), want %q", data, err, "*\n")
	}

	// --session names another session of the same task: its own record,
	// unprefixed — the id did not come from the environment. The option comes
	// before the task and reads the same spelled out or glued to its value.
	bindTask(t, dir+" -> session sess_b\n", "--session", "sess_b", dir)
	bindTask(t, dir+" -> session sess_c\n", "--session=sess_c", dir)
	for _, id := range []string{"sess_b", "sess_c"} {
		if _, err := os.Stat(filepath.Join(".bonsai", ".runtime", "sessions", id+".json")); err != nil {
			t.Errorf("the record of %s is missing: %v", id, err)
		}
	}
	if line, _, err := hookLine(t, `{"session_id":"sess_b"}`); err != nil || line != "[bonsai] session task: "+dir+" (planning) → bonsai-plan" {
		t.Errorf("hook for sess_b = %q, %v; want the session task line", line, err)
	}

	// Binding again replaces: one session, one task at a time.
	other := newTask(t, "other", "Other")
	bindTask(t, other+" -> session sess_a\n", "other")
	if data, err := os.ReadFile(filepath.Join(".bonsai", ".runtime", "sessions", "zcode-sess_a.json")); err != nil || !strings.Contains(string(data), `"task": "`+other+`"`) {
		t.Errorf("record after rebinding = %q (%v), want %s", data, err, other)
	}
}

// TestBindRequiresSessionID: with no valid id from --session or the
// environment, bind is an error and writes nothing.
func TestBindRequiresSessionID(t *testing.T) {
	noSession(t)
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")

	out, err := captureStdout(t, func() error { return run([]string{"task", "bind", "demo"}) })
	if err == nil || !strings.Contains(err.Error(), "no session id (pass --session <id>)") || out != "" {
		t.Errorf("bind without a session = %q, %v; want the no session id error", out, err)
	}

	// An explicit id off the whitelist is refused by name.
	out, err = captureStdout(t, func() error { return run([]string{"task", "bind", "--session", "../x", "demo"}) })
	if err == nil || !strings.Contains(err.Error(), `invalid session id "../x"`) || out != "" {
		t.Errorf("bind with an invalid id = %q, %v; want the invalid session id error", out, err)
	}
	if _, err := os.Stat(filepath.Join(".bonsai", ".runtime")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused bind left .bonsai/.runtime behind, stat err = %v", err)
	}

	// An invalid --session steps aside for a valid id in the environment.
	t.Setenv("ZCODE_SESSION_ID", "sess_a")
	bindTask(t, dir+" -> session sess_a\n", "--session", "../x", "demo")
}

// TestBindOptionAfterTaskIsUsageError pins the argument order: the options
// come before the task. flag stops at the first non-flag argument, so
// --session written after the task is not read — the command answers with
// its usage, exits non-zero, and writes no record, however valid the id.
func TestBindOptionAfterTaskIsUsageError(t *testing.T) {
	t.Setenv("ZCODE_SESSION_ID", "sess_a") // a plain `bind demo` would succeed
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")

	for _, args := range [][]string{
		{"task", "bind", "demo", "--session", "sess_b"},
		{"task", "bind", dir, "--session=sess_b"},
	} {
		stdout, _, err := captureOutput(t, func() error { return run(args) })
		if err == nil || !strings.Contains(err.Error(), bindUsage) {
			t.Errorf("run(%q) = %v, want the usage error", args, err)
		}
		if stdout != "" {
			t.Errorf("run(%q) printed %q, want nothing", args, stdout)
		}
	}
	if _, err := os.Stat(filepath.Join(".bonsai", ".runtime")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused bind left .bonsai/.runtime behind, stat err = %v", err)
	}
}

// TestBindUsageText pins the usage as written: the bind lines in the task
// usage, every description of that block starting where the others do, the
// task and hook lines of the root usage, and the one-line usage of the
// command itself.
func TestBindUsageText(t *testing.T) {
	if want := "  bind [--session <id>] <task>\n" + strings.Repeat(" ", 24) + "bind this session to a task\n"; !strings.Contains(taskUsage, want) {
		t.Errorf("taskUsage lacks\n%q\n%s", want, taskUsage)
	}
	// Every description of the command block starts in column 25 — on the
	// command's line, or, for bind, on the line under it.
	for line := range strings.SplitSeq(taskUsage, "\n") {
		rest, ok := strings.CutPrefix(line, "  ")
		if !ok {
			continue // only the command lines are indented two spaces
		}
		gap := strings.Index(rest, "  ") // between a command and its description
		if gap < 0 {
			continue // bind's own line: its description is the line under it
		}
		if start := 2 + gap + (len(rest[gap:]) - len(strings.TrimLeft(rest[gap:], " "))); start != 24 {
			t.Errorf("%q: description starts in column %d, want 25", strings.TrimSpace(line), start+1)
		}
	}
	if !strings.Contains(rootUsage, "\n  task    task lifecycle: new, list, advance, bind\n") {
		t.Errorf("rootUsage's task line is not as written:\n%s", rootUsage)
	}
	if !strings.Contains(rootUsage, "\n  hook    SessionStart hook: one line naming the session task, or pointing to the workflow") {
		t.Errorf("rootUsage's hook line is not as written:\n%s", rootUsage)
	}
	if bindUsage != "usage: bonsai task bind [--session <id>] <task>" {
		t.Errorf("bindUsage = %q", bindUsage)
	}
}

// TestBindRejectsFinishedTask: a finished task is no session's task — nor is
// one that does not exist, nor a mistaken argument list.
func TestBindRejectsFinishedTask(t *testing.T) {
	noSession(t)
	t.Setenv("ZCODE_SESSION_ID", "sess_a")
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")
	if err := os.WriteFile(filepath.Join(".bonsai", "tasks", dir, "task.json"), []byte("{\n  \"status\": \"finished\",\n  \"title\": \"Demo\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"finished task", []string{"task", "bind", "demo"}, "finished"},
		{"finished task by directory name", []string{"task", "bind", dir}, "finished"},
		{"finished task through --session", []string{"task", "bind", "--session", "sess_b", "demo"}, "finished"},
		{"no such task", []string{"task", "bind", "nope"}, "no task matching"},
		{"no argument", []string{"task", "bind"}, "usage: bonsai task bind"},
		{"two arguments", []string{"task", "bind", "demo", "demo"}, "usage: bonsai task bind"},
		{"option after the task", []string{"task", "bind", "demo", "--session", "sess_b"}, "usage: bonsai task bind"},
		{"stray flag", []string{"task", "bind", "--stray", "demo"}, "flag provided but not defined"},
		{"flag without a value", []string{"task", "bind", "--session"}, "flag needs an argument"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out, _, err := captureOutput(t, func() error { return run(tt.args) })
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("run(%q) = %v, want an error containing %q", tt.args, err, tt.wantErr)
			}
			if out != "" {
				t.Errorf("run(%q) printed %q, want nothing", tt.args, out)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(".bonsai", ".runtime")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused bind left .bonsai/.runtime behind, stat err = %v", err)
	}
}

// TestRunInitHookTrustLine covers where init says the hook will need trust:
// once per selected hook platform, after any note on the config and before
// the restart hint — Claude Code first when both are selected, and none
// without a hook platform.
func TestRunInitHookTrustLine(t *testing.T) {
	claudeLine, zcodeLine := hookTrustLine(assets.PlatformClaude), hookTrustLine(assets.PlatformZCode)

	t.Run("zcode selected", func(t *testing.T) {
		t.Chdir(t.TempDir())
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "codex,zcode"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		if n := strings.Count(out, zcodeLine); n != 1 {
			t.Errorf("%d zcode trust lines, want 1:\n%s", n, out)
		}
		if strings.Contains(out, claudeLine) {
			t.Errorf("init without claude promised a Claude Code trust request:\n%s", out)
		}
		if trust, restart := strings.Index(out, zcodeLine), strings.Index(out, "Restart the session"); trust < 0 || restart < trust {
			t.Errorf("the trust line should come before the restart hint:\n%s", out)
		}
	})

	t.Run("claude selected", func(t *testing.T) {
		t.Chdir(t.TempDir())
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "claude,codex"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		if n := strings.Count(out, claudeLine); n != 1 {
			t.Errorf("%d claude trust lines, want 1:\n%s", n, out)
		}
		if strings.Contains(out, zcodeLine) {
			t.Errorf("init without zcode promised a ZCode trust request:\n%s", out)
		}
		if trust, restart := strings.Index(out, claudeLine), strings.Index(out, "Restart the session"); trust < 0 || restart < trust {
			t.Errorf("the trust line should come before the restart hint:\n%s", out)
		}
	})

	t.Run("both selected: claude first", func(t *testing.T) {
		t.Chdir(t.TempDir())
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "zcode,claude"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		claude, zcode := strings.Index(out, claudeLine), strings.Index(out, zcodeLine)
		if claude < 0 || zcode < 0 || zcode < claude {
			t.Errorf("want the claude trust line, then zcode's:\n%s", out)
		}
	})

	t.Run("no hook platform selected", func(t *testing.T) {
		t.Chdir(t.TempDir())
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "codex"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		if strings.Contains(out, claudeLine) || strings.Contains(out, zcodeLine) {
			t.Errorf("init without a hook platform promised a trust request:\n%s", out)
		}
	})

	t.Run("a note on the config comes first", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := os.MkdirAll(".zcode", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(".zcode", "config.json"), []byte(`{"hooks":{"enabled":false,"events":{}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "zcode"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		note, trust, restart := strings.Index(out, wantHookOffNote), strings.Index(out, zcodeLine), strings.Index(out, "Restart the session")
		if note < 0 || trust < note || restart < trust {
			t.Errorf("want the note, then the trust line, then the restart hint:\n%s", out)
		}
	})
}

// wantHookOffNote is the note on a config whose hooks are switched off, as
// the user reads it.
const wantHookOffNote = "hooks.enabled is false in .zcode/config.json; the SessionStart hook stays off until you set it to true"

// TestRunUpdateHookTrustLine covers update's side for ZCode: the trust line
// only when this pass wrote the entry — not on a clean pass, not on a
// conflict, where the summary stays the last line; yes once --force puts the
// entry back.
func TestRunUpdateHookTrustLine(t *testing.T) {
	zcodeLine := hookTrustLine(assets.PlatformZCode)
	t.Chdir(t.TempDir())
	if _, err := captureStdout(t, func() error {
		return runInitWith([]string{"--platform", "zcode"}, strings.NewReader(""))
	}); err != nil {
		t.Fatalf("init: %v", err)
	}

	out, err := captureStdout(t, func() error { return run([]string{"update"}) })
	if err != nil {
		t.Fatalf("clean update: %v", err)
	}
	if strings.Contains(out, zcodeLine) {
		t.Errorf("a clean update promised a trust request:\n%s", out)
	}

	if err := os.WriteFile(filepath.Join(".zcode", "config.json"), []byte(`{"hooks":{"enabled":true,"events":{"SessionStart":[]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = captureStdout(t, func() error { return run([]string{"update"}) })
	var ec *exitError
	if !errors.As(err, &ec) || ec.code != 1 {
		t.Fatalf("update over a removed entry = %v, want exit code 1", err)
	}
	if strings.Contains(out, zcodeLine) {
		t.Errorf("a conflicted update promised a trust request:\n%s", out)
	}
	if last := out[strings.LastIndex(strings.TrimSuffix(out, "\n"), "\n")+1:]; last != "1 conflict (use --force to overwrite): .zcode/config.json\n" {
		t.Errorf("last line = %q, want the conflict summary", last)
	}

	out, err = captureStdout(t, func() error { return run([]string{"update", "--force"}) })
	if err != nil {
		t.Fatalf("update --force: %v", err)
	}
	if !strings.Contains(out, zcodeLine) {
		t.Errorf("update --force wrote the entry without asking for trust:\n%s", out)
	}
}

// TestRunUpdateHookTrustLineClaude covers the same for Claude Code, including
// the conflict summary naming .claude/settings.json.
func TestRunUpdateHookTrustLineClaude(t *testing.T) {
	claudeLine := hookTrustLine(assets.PlatformClaude)
	t.Chdir(t.TempDir())
	if _, err := captureStdout(t, func() error {
		return runInitWith([]string{"--platform", "claude"}, strings.NewReader(""))
	}); err != nil {
		t.Fatalf("init: %v", err)
	}

	out, err := captureStdout(t, func() error { return run([]string{"update"}) })
	if err != nil {
		t.Fatalf("clean update: %v", err)
	}
	if strings.Contains(out, claudeLine) {
		t.Errorf("a clean update promised a trust request:\n%s", out)
	}

	if err := os.WriteFile(filepath.Join(".claude", "settings.json"), []byte(`{"hooks":{"SessionStart":[]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = captureStdout(t, func() error { return run([]string{"update"}) })
	var ec *exitError
	if !errors.As(err, &ec) || ec.code != 1 {
		t.Fatalf("update over a removed entry = %v, want exit code 1", err)
	}
	if strings.Contains(out, claudeLine) {
		t.Errorf("a conflicted update promised a trust request:\n%s", out)
	}
	if last := out[strings.LastIndex(strings.TrimSuffix(out, "\n"), "\n")+1:]; last != "1 conflict (use --force to overwrite): .claude/settings.json\n" {
		t.Errorf("last line = %q, want the conflict summary", last)
	}

	out, err = captureStdout(t, func() error { return run([]string{"update", "--force"}) })
	if err != nil {
		t.Fatalf("update --force: %v", err)
	}
	if !strings.Contains(out, claudeLine) {
		t.Errorf("update --force wrote the entry without asking for trust:\n%s", out)
	}
}

// TestRunInitHookTrustLineMCode covers MCode's trust line: init says the
// project hook has to be turned on in MCode's settings, once, after notes and
// before the restart hint — and all three hook platforms come in canonical
// order.
func TestRunInitHookTrustLineMCode(t *testing.T) {
	mcodeLine := hookTrustLine(assets.PlatformMCode)
	claudeLine, zcodeLine := hookTrustLine(assets.PlatformClaude), hookTrustLine(assets.PlatformZCode)

	t.Run("mcode selected", func(t *testing.T) {
		isolateMCodeData(t)
		t.Chdir(t.TempDir())
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "mcode"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		if n := strings.Count(out, mcodeLine); n != 1 {
			t.Errorf("%d mcode trust lines, want 1:\n%s", n, out)
		}
		if strings.Contains(out, claudeLine) || strings.Contains(out, zcodeLine) {
			t.Errorf("init without claude or zcode promised their trust lines:\n%s", out)
		}
		if trust, restart := strings.Index(out, mcodeLine), strings.Index(out, "Restart the session"); trust < 0 || restart < trust {
			t.Errorf("the trust line should come before the restart hint:\n%s", out)
		}
	})

	t.Run("all selected: claude, zcode, mcode", func(t *testing.T) {
		isolateMCodeData(t)
		t.Chdir(t.TempDir())
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "all"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		claude, zcode, mcode := strings.Index(out, claudeLine), strings.Index(out, zcodeLine), strings.Index(out, mcodeLine)
		if claude < 0 || zcode < claude || mcode < zcode {
			t.Errorf("want the claude, zcode, then mcode trust lines:\n%s", out)
		}
	})

	t.Run("mcode not selected", func(t *testing.T) {
		t.Chdir(t.TempDir())
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "claude,codex"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		if strings.Contains(out, mcodeLine) {
			t.Errorf("init without mcode promised an MCode hook request:\n%s", out)
		}
	})
}

// TestRunUpdateHookTrustLineMCode covers update's side for MCode: the trust
// line only when this pass wrote the entry — not on a clean pass, not on a
// conflict, where the summary stays the last line; yes once --force puts the
// entry back.
func TestRunUpdateHookTrustLineMCode(t *testing.T) {
	mcodeLine := hookTrustLine(assets.PlatformMCode)
	isolateMCodeData(t)
	t.Chdir(t.TempDir())
	if _, err := captureStdout(t, func() error {
		return runInitWith([]string{"--platform", "mcode"}, strings.NewReader(""))
	}); err != nil {
		t.Fatalf("init: %v", err)
	}

	out, err := captureStdout(t, func() error { return run([]string{"update"}) })
	if err != nil {
		t.Fatalf("clean update: %v", err)
	}
	if strings.Contains(out, mcodeLine) {
		t.Errorf("a clean update promised a trust request:\n%s", out)
	}

	if err := os.WriteFile(filepath.Join(".minimax", "hooks.json"), []byte(`{"hooks":{"SessionStart":[]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = captureStdout(t, func() error { return run([]string{"update"}) })
	var ec *exitError
	if !errors.As(err, &ec) || ec.code != 1 {
		t.Fatalf("update over a removed entry = %v, want exit code 1", err)
	}
	if strings.Contains(out, mcodeLine) {
		t.Errorf("a conflicted update promised a trust request:\n%s", out)
	}
	if last := out[strings.LastIndex(strings.TrimSuffix(out, "\n"), "\n")+1:]; last != "1 conflict (use --force to overwrite): .minimax/hooks.json\n" {
		t.Errorf("last line = %q, want the conflict summary", last)
	}

	out, err = captureStdout(t, func() error { return run([]string{"update", "--force"}) })
	if err != nil {
		t.Fatalf("update --force: %v", err)
	}
	if !strings.Contains(out, mcodeLine) {
		t.Errorf("update --force wrote the entry without asking for MCode's hook to be turned on:\n%s", out)
	}
}

// TestRunUpdateMCodeToClaude covers switching platforms through update:
// --platform claude takes the mcode entry back out, stops recording mcode in
// the manifest, and writes .claude/settings.json.
func TestRunUpdateMCodeToClaude(t *testing.T) {
	isolateMCodeData(t)
	dir := t.TempDir()
	t.Chdir(dir)
	if _, err := captureStdout(t, func() error {
		return runInitWith([]string{"--platform", "mcode"}, strings.NewReader(""))
	}); err != nil {
		t.Fatalf("init: %v", err)
	}

	out, err := captureStdout(t, func() error {
		return run([]string{"update", "--platform", "claude"})
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if !strings.Contains(out, "platforms: claude") {
		t.Errorf("update output should report claude only:\n%s", out)
	}
	if data, err := os.ReadFile(filepath.Join(dir, ".minimax", "hooks.json")); err != nil {
		t.Fatal(err)
	} else if strings.Contains(string(data), "bonsai hook session-start") {
		t.Errorf(".minimax/hooks.json still carries the mcode entry:\n%s", data)
	}
	if !pathExists(t, dir, ".claude/settings.json") {
		t.Error("update --platform claude should write .claude/settings.json")
	}
	m := readTestManifest(t, dir)
	if want := []string{"claude"}; !reflect.DeepEqual(m.Platforms, want) || !reflect.DeepEqual(m.Hooks, want) {
		t.Errorf("manifest platforms/hooks = %v/%v, want %v/%v", m.Platforms, m.Hooks, want, want)
	}
}

// TestHookSessionStartProjectAnchor covers CLAUDE_PROJECT_DIR: Claude Code's
// hook runs in the session's current directory, which can drift into a task
// worktree holding its own .bonsai/ but no tasks or session records — so the
// hook finds the project root from the anchor first and falls back to the
// current directory only when it leads nowhere.
func TestHookSessionStartProjectAnchor(t *testing.T) {
	noSession(t)
	t.Chdir(t.TempDir())
	a, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(a, ".bonsai", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := newTask(t, "demo", "Demo")
	bindTask(t, dir+" -> session sess_a\n", "--session", "sess_a", "demo")
	want := "[bonsai] session task: " + dir + " (planning) → bonsai-plan"
	const input = `{"session_id":"sess_a","hook_event_name":"SessionStart","source":"compact"}`

	sub := filepath.Join(a, "sub", "dir")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing")

	// b stands in for a worktree checkout: a .bonsai/ with the tracked archive
	// directory but no tasks and no session records.
	b := t.TempDir()
	if err := os.MkdirAll(filepath.Join(b, ".bonsai", "tasks", "archive"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Run("from the worktree: anchor leads to the main checkout", func(t *testing.T) {
		t.Chdir(b)
		t.Setenv("CLAUDE_PROJECT_DIR", a)
		if line, stderr, err := hookLine(t, input); err != nil || stderr != "" || line != want {
			t.Errorf("hook = %q, %q, %v; want %q", line, stderr, err, want)
		}
	})

	t.Run("anchor is a subdirectory of the project", func(t *testing.T) {
		t.Chdir(b)
		t.Setenv("CLAUDE_PROJECT_DIR", sub)
		if line, stderr, err := hookLine(t, input); err != nil || stderr != "" || line != want {
			t.Errorf("hook = %q, %q, %v; want %q", line, stderr, err, want)
		}
	})

	t.Run("from the worktree: unset or missing anchor falls back to cwd", func(t *testing.T) {
		t.Chdir(b)
		anchor := "[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start"
		for _, tt := range []struct{ name, dir string }{
			{"unset", ""},
			{"missing", missing},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Setenv("CLAUDE_PROJECT_DIR", tt.dir)
				stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(input)))
				if want := hookJSON(anchor); err != nil || stderr != "" || stdout != want {
					t.Errorf("hook = %q, %q, %v; want %q", stdout, stderr, err, want)
				}
			})
		}
	})

	t.Run("from the project: bad anchor falls back to cwd", func(t *testing.T) {
		t.Chdir(a)
		for _, tt := range []struct{ name, dir string }{
			{"unset", ""},
			{"missing", missing},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Setenv("CLAUDE_PROJECT_DIR", tt.dir)
				if line, stderr, err := hookLine(t, input); err != nil || stderr != "" || line != want {
					t.Errorf("hook = %q, %q, %v; want %q", line, stderr, err, want)
				}
			})
		}
	})

	t.Run("other commands ignore the anchor", func(t *testing.T) {
		t.Chdir(b)
		t.Setenv("CLAUDE_PROJECT_DIR", a)
		out, err := captureStdout(t, func() error { return run([]string{"task", "new", "zzx", "Zzx"}) })
		if err != nil {
			t.Fatalf("task new: %v", err)
		}
		created := filepath.Join(b, ".bonsai", "tasks", filepath.Base(strings.TrimSpace(out)))
		if _, err := os.Stat(created); err != nil {
			t.Errorf("task not created under the cwd project: %v", err)
		}
		if matches, _ := filepath.Glob(filepath.Join(a, ".bonsai", "tasks", "*-zzx")); len(matches) != 0 {
			t.Errorf("CLAUDE_PROJECT_DIR leaked into task new: created %v", matches)
		}
	})
}

// mcodeHookInput is the SessionStart hook's stdin as MCode sends it: the
// session id rides stdin, never the environment.
const mcodeHookInput = `{"source":"startup","hook_event_name":"SessionStart","session_id":"mvs_demo"}`

// TestHookSessionStartMCodePlainText covers MCode's hook output: the bound
// task comes back as one plain-text line with no JSON envelope, an error line
// takes the same plain form, and a project with no tasks gets the plain-text
// line asking whether to start a task.
func TestHookSessionStartMCodePlainText(t *testing.T) {
	noSession(t)
	t.Setenv("MCODE_APP_SCHEME", "minimax-cn")
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")
	bindTask(t, dir+" -> session mvs_demo\n", "--session", "mvs_demo", "demo")
	want := "[bonsai] session task: " + dir + " (planning) → bonsai-plan\n"

	stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(mcodeHookInput)))
	if err != nil || stderr != "" {
		t.Fatalf("hook = %v, stderr %q; want exit 0 and nothing on stderr", err, stderr)
	}
	if stdout != want {
		t.Errorf("hook stdout = %q, want %q", stdout, want)
	}
	if strings.Contains(stdout, "{") {
		t.Errorf("mcode hook stdout carries JSON: %q", stdout)
	}

	// The id from --session instead of stdin gets the same plain line.
	stdout, stderr, err = captureOutput(t, func() error {
		return runSessionStartHook([]string{"--session", "mvs_demo"}, strings.NewReader(""))
	})
	if err != nil || stderr != "" || stdout != want {
		t.Errorf("hook --session = %q, %q, %v; want %q", stdout, stderr, err, want)
	}

	t.Run("no tasks: plain-text question line", func(t *testing.T) {
		noSession(t)
		t.Setenv("MCODE_APP_SCHEME", "minimax-cn")
		chdirProject(t)
		stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(mcodeHookInput)))
		if want := "[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start\n"; err != nil || stderr != "" || stdout != want {
			t.Errorf("hook = %q, %q, %v; want %q", stdout, stderr, err, want)
		}
		if strings.Contains(stdout, "{") {
			t.Errorf("mcode hook stdout carries JSON: %q", stdout)
		}
	})

	t.Run("error line is plain text", func(t *testing.T) {
		noSession(t)
		t.Setenv("MCODE_APP_SCHEME", "minimax-cn")
		chdirProject(t)
		broken := filepath.Join(".bonsai", "tasks", "12-20-broken", "task.json")
		if err := os.MkdirAll(filepath.Dir(broken), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(broken, []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(mcodeHookInput)))
		if err != nil || stderr != "" {
			t.Fatalf("hook = %v, stderr %q; want exit 0 and nothing on stderr", err, stderr)
		}
		line := strings.TrimSuffix(stdout, "\n")
		if !strings.HasPrefix(line, "[bonsai] hook error: ") || !strings.Contains(line, "task.json") || !strings.HasSuffix(line, " · tell the user") {
			t.Errorf("hook stdout = %q, want the plain-text error line", stdout)
		}
		if !strings.HasSuffix(stdout, "\n") || strings.Count(stdout, "\n") != 1 || strings.Contains(stdout, "{") {
			t.Errorf("hook stdout = %q, want one plain line with no JSON", stdout)
		}
	})
}

// TestBindMCodePrefixedRecord covers MCode's binding: the id comes from
// --session and the record carries the mcode prefix; without --session there
// is no id to bind.
func TestBindMCodePrefixedRecord(t *testing.T) {
	noSession(t)
	t.Setenv("MCODE_APP_SCHEME", "minimax-cn")
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")

	bindTask(t, dir+" -> session mvs_demo\n", "--session", "mvs_demo", "demo")
	data, err := os.ReadFile(filepath.Join(".bonsai", ".runtime", "sessions", "mcode-mvs_demo.json"))
	if err != nil {
		t.Fatalf("reading the record: %v", err)
	}
	if want := "{\n  \"task\": \"" + dir + "\"\n}\n"; string(data) != want {
		t.Errorf("record = %q, want %q", data, want)
	}
	if _, err := os.Stat(filepath.Join(".bonsai", ".runtime", "sessions", "mvs_demo.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an unprefixed mvs_demo.json was written, stat err = %v", err)
	}

	out, err := captureStdout(t, func() error { return run([]string{"task", "bind", "demo"}) })
	if err == nil || !strings.Contains(err.Error(), "no session id (pass --session <id>)") || out != "" {
		t.Errorf("bind without a session = %q, %v; want the no session id error", out, err)
	}
}

// TestHookSessionStartNonMCodeEnvelope covers the other platforms: with the
// MCode flags clear, ZCode's or Claude Code's session yields the JSON
// envelope around the same line.
func TestHookSessionStartNonMCodeEnvelope(t *testing.T) {
	for _, tt := range []struct {
		name string
		env  map[string]string
	}{
		{"zcode", map[string]string{"ZCODE_SESSION_ID": "mvs_demo"}},
		{"claude code", map[string]string{"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "mvs_demo"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			noSession(t)
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			chdirProject(t)
			dir := newTask(t, "demo", "Demo")
			bindTask(t, dir+" -> session mvs_demo\n", "demo")

			stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(mcodeHookInput)))
			if err != nil || stderr != "" {
				t.Fatalf("hook = %v, stderr %q; want exit 0 and nothing on stderr", err, stderr)
			}
			if want := hookJSON("[bonsai] session task: " + dir + " (planning) → bonsai-plan"); stdout != want {
				t.Errorf("hook stdout = %q\nwant %q", stdout, want)
			}
		})
	}
}

// TestHookSessionStartMCodeProjectAnchor covers MCode's root anchor:
// MINIMAX_PROJECT_DIR wins over CLAUDE_PROJECT_DIR and a .bonsai/ decoy in
// the working directory; with only CLAUDE_PROJECT_DIR set the hook keeps
// Claude Code's behavior (JSON envelope); when both anchors lead nowhere the
// current directory is used.
func TestHookSessionStartMCodeProjectAnchor(t *testing.T) {
	noSession(t)
	t.Chdir(t.TempDir())
	a, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(a, ".bonsai", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := newTask(t, "demo", "Demo")
	t.Setenv("MCODE_APP_SCHEME", "minimax-cn")
	bindTask(t, dir+" -> session mvs_demo\n", "--session", "mvs_demo", "demo")
	line := "[bonsai] session task: " + dir + " (planning) → bonsai-plan"

	// b stands in for a worktree checkout: a .bonsai/ with the tracked archive
	// directory but no tasks and no session records.
	b := t.TempDir()
	if err := os.MkdirAll(filepath.Join(b, ".bonsai", "tasks", "archive"), 0o755); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing")

	// runMCodeHook runs the hook the way MCode's hook subprocess does:
	// MINIMAX_HOOKS_DIR is set, MCODE_APP_SCHEME is not, and the anchors are
	// whatever the case supplies.
	runMCodeHook := func(t *testing.T, cwd string, env map[string]string) (string, string, error) {
		t.Helper()
		t.Chdir(cwd)
		for _, key := range []string{"MCODE_APP_SCHEME", "MINIMAX_HOOKS_DIR", "MINIMAX_PROJECT_DIR", "CLAUDE_PROJECT_DIR"} {
			t.Setenv(key, "")
		}
		t.Setenv("MINIMAX_HOOKS_DIR", filepath.Join(a, ".minimax"))
		for key, value := range env {
			t.Setenv(key, value)
		}
		return captureOutput(t, withStdin(strings.NewReader(mcodeHookInput)))
	}

	t.Run("MINIMAX_PROJECT_DIR anchors from a decoy worktree", func(t *testing.T) {
		stdout, stderr, err := runMCodeHook(t, b, map[string]string{"MINIMAX_PROJECT_DIR": a})
		if err != nil || stderr != "" || stdout != line+"\n" {
			t.Errorf("hook = %q, %q, %v; want %q", stdout, stderr, err, line+"\n")
		}
	})

	t.Run("MINIMAX_PROJECT_DIR wins over CLAUDE_PROJECT_DIR", func(t *testing.T) {
		stdout, stderr, err := runMCodeHook(t, b, map[string]string{"MINIMAX_PROJECT_DIR": a, "CLAUDE_PROJECT_DIR": b})
		if err != nil || stderr != "" || stdout != line+"\n" {
			t.Errorf("hook = %q, %q, %v; want %q", stdout, stderr, err, line+"\n")
		}
	})

	t.Run("only CLAUDE_PROJECT_DIR: Claude Code behavior, JSON envelope", func(t *testing.T) {
		noSession(t)
		t.Chdir(b)
		t.Setenv("CLAUDE_PROJECT_DIR", a)
		stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(mcodeHookInput)))
		if err != nil || stderr != "" {
			t.Fatalf("hook = %v, stderr %q; want exit 0 and nothing on stderr", err, stderr)
		}
		if want := hookJSON(line); stdout != want {
			t.Errorf("hook stdout = %q\nwant %q", stdout, want)
		}
	})

	t.Run("both anchors invalid: falls back to cwd", func(t *testing.T) {
		stdout, stderr, err := runMCodeHook(t, a, map[string]string{"MINIMAX_PROJECT_DIR": missing, "CLAUDE_PROJECT_DIR": missing})
		if err != nil || stderr != "" || stdout != line+"\n" {
			t.Errorf("hook = %q, %q, %v; want %q", stdout, stderr, err, line+"\n")
		}
	})
}

// TestHookSessionStartMCodeCandidateRecord covers the candidate names: a
// binding kept under mcode-<id>.json is read even when the hook runs with no
// MCode flag at all, and the output is the JSON envelope of the other
// platforms.
func TestHookSessionStartMCodeCandidateRecord(t *testing.T) {
	noSession(t)
	t.Setenv("MCODE_APP_SCHEME", "minimax-cn")
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")
	bindTask(t, dir+" -> session mvs_demo\n", "--session", "mvs_demo", "demo")

	noSession(t) // no harness flag: the lookup is unprefixed
	stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(mcodeHookInput)))
	if err != nil || stderr != "" {
		t.Fatalf("hook = %v, stderr %q; want exit 0 and nothing on stderr", err, stderr)
	}
	if want := hookJSON("[bonsai] session task: " + dir + " (planning) → bonsai-plan"); stdout != want {
		t.Errorf("hook stdout = %q\nwant %q", stdout, want)
	}
}

// opencodeSession is the environment of a command OpenCode's shell tool
// runs: both variables on every command, read before any other harness's.
func opencodeSession(t *testing.T) {
	t.Helper()
	t.Setenv("OPENCODE", "1")
	t.Setenv("OPENCODE_SESSION_ID", "ses_a")
}

// opencodeHookInput is the SessionStart hook's stdin as Bonsai's OpenCode
// plugin sends it: the session id — on stdin and in the environment, one
// and the same — and the project root as cwd.
const opencodeHookInput = `{"session_id":"ses_a","hook_event_name":"SessionStart","cwd":"/tmp/p"}`

// lastLine is the final line of a command's output, its newline included.
func lastLine(out string) string {
	return out[strings.LastIndex(strings.TrimSuffix(out, "\n"), "\n")+1:]
}

// cwd is the test's working directory.
func cwd(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}

// TestBindOpenCodePrefixedRecord covers OpenCode's binding, which needs no
// --session: the id is the one OpenCode's shell tool puts on every command,
// the record carries the opencode prefix, and a Claude Code session's
// variables, inherited from whatever started the server, move nothing.
func TestBindOpenCodePrefixedRecord(t *testing.T) {
	noSession(t)
	opencodeSession(t)
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")
	sessions := filepath.Join(".bonsai", ".runtime", "sessions")

	bindTask(t, dir+" -> session ses_a\n", "demo")
	data, err := os.ReadFile(filepath.Join(sessions, "opencode-ses_a.json"))
	if err != nil {
		t.Fatalf("reading the record: %v", err)
	}
	if want := "{\n  \"task\": \"" + dir + "\"\n}\n"; string(data) != want {
		t.Errorf("record = %q, want %q", data, want)
	}
	if _, err := os.Stat(filepath.Join(sessions, "ses_a.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an unprefixed ses_a.json was written, stat err = %v", err)
	}

	// Inside a server that inherited a Claude Code session's variables:
	// OPENCODE is read first, and the same record is written again.
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess_c")
	bindTask(t, dir+" -> session ses_a\n", "demo")
	if _, err := os.Stat(filepath.Join(sessions, "claude-sess_c.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a record was written under the inherited Claude Code id, stat err = %v", err)
	}
	if files, err := os.ReadDir(sessions); err != nil || len(files) != 1 {
		t.Errorf("%d record files (%v), want the one of the OpenCode session", len(files), err)
	}
}

// TestHookSessionStartOpenCode covers the hook as Bonsai's OpenCode plugin
// runs it — the session id on stdin and in the environment, one and the
// same — and the candidate names: a record a bonsai that knows no OpenCode
// wrote without the prefix is read just the same.
func TestHookSessionStartOpenCode(t *testing.T) {
	noSession(t)
	opencodeSession(t)
	chdirProject(t)
	dir := newTask(t, "demo", "Demo")
	bindTask(t, dir+" -> session ses_a\n", "demo")
	want := hookJSON("[bonsai] session task: " + dir + " (planning) → bonsai-plan")

	stdout, stderr, err := captureOutput(t, withStdin(strings.NewReader(opencodeHookInput)))
	if err != nil || stderr != "" || stdout != want {
		t.Errorf("hook = %q, %q, %v; want %q", stdout, stderr, err, want)
	}

	sessions := filepath.Join(".bonsai", ".runtime", "sessions")
	if err := os.Rename(filepath.Join(sessions, "opencode-ses_a.json"), filepath.Join(sessions, "ses_a.json")); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err = captureOutput(t, withStdin(strings.NewReader(opencodeHookInput)))
	if err != nil || stderr != "" || stdout != want {
		t.Errorf("hook over the unprefixed record = %q, %q, %v; want %q", stdout, stderr, err, want)
	}
}

// TestRunInitOpenCodeHookLine covers where init says the hook now lives on
// OpenCode: once, after the other platforms' trust lines and before the
// restart hint, whenever opencode is selected — and never without it.
func TestRunInitOpenCodeHookLine(t *testing.T) {
	init := func(t *testing.T, platforms string) string {
		t.Helper()
		isolateMCodeData(t)
		t.Chdir(t.TempDir())
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", platforms}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("init: %v", err)
		}
		return out
	}

	t.Run("opencode selected", func(t *testing.T) {
		out := init(t, "opencode")
		if n := strings.Count(out, openCodeHookLine); n != 1 {
			t.Errorf("%d OpenCode hook lines, want 1:\n%s", n, out)
		}
		if line, restart := strings.Index(out, openCodeHookLine), strings.Index(out, "Restart the session"); line < 0 || restart < line {
			t.Errorf("the hook line should come before the restart hint:\n%s", out)
		}
	})

	t.Run("all selected: after the trust lines", func(t *testing.T) {
		out := init(t, "all")
		if n := strings.Count(out, openCodeHookLine); n != 1 {
			t.Errorf("%d OpenCode hook lines, want 1:\n%s", n, out)
		}
		line := strings.Index(out, openCodeHookLine)
		for _, p := range []assets.Platform{assets.PlatformClaude, assets.PlatformZCode, assets.PlatformMCode} {
			if trust := strings.Index(out, hookTrustLine(p)); trust < 0 || line < trust {
				t.Errorf("the %s trust line should come before the OpenCode hook line:\n%s", p, out)
			}
		}
	})

	t.Run("opencode not selected", func(t *testing.T) {
		out := init(t, "codex")
		if strings.Contains(out, openCodeHookLine) {
			t.Errorf("init without opencode announced its plugin:\n%s", out)
		}
	})
}

// TestRunUpdateOpenCodeHookLine covers update's side for OpenCode: the hook
// line only on a pass that wrote the plugin — not on a clean pass, not on a
// conflict, where the summary stays the last line; yes once --force puts
// the plugin back; never on a pass that retires it; and yes on a pass that
// installs it anew, whether opencode was just selected or the manifest
// simply predates the plugin.
func TestRunUpdateOpenCodeHookLine(t *testing.T) {
	init := func(t *testing.T, platforms string) {
		t.Helper()
		isolateMCodeData(t)
		t.Chdir(t.TempDir())
		if _, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", platforms}, strings.NewReader(""))
		}); err != nil {
			t.Fatalf("init: %v", err)
		}
	}
	update := func(t *testing.T, args ...string) (string, error) {
		t.Helper()
		return captureStdout(t, func() error { return run(append([]string{"update"}, args...)) })
	}
	const plugin = assets.OpenCodePlugin

	t.Run("clean, then removed, then forced back", func(t *testing.T) {
		init(t, "opencode")
		out, err := update(t)
		if err != nil {
			t.Fatalf("clean update: %v", err)
		}
		if strings.Contains(out, openCodeHookLine) {
			t.Errorf("a clean update announced the plugin:\n%s", out)
		}

		if err := os.Remove(filepath.FromSlash(plugin)); err != nil {
			t.Fatal(err)
		}
		out, err = update(t)
		var ec *exitError
		if !errors.As(err, &ec) || ec.code != 1 {
			t.Fatalf("update over the removed plugin = %v, want exit code 1", err)
		}
		if strings.Contains(out, openCodeHookLine) {
			t.Errorf("a conflicted update announced the plugin:\n%s", out)
		}
		if last := lastLine(out); last != "1 conflict (use --force to overwrite): "+plugin+"\n" {
			t.Errorf("last line = %q, want the conflict summary", last)
		}

		out, err = update(t, "--force")
		if err != nil {
			t.Fatalf("update --force: %v", err)
		}
		if !strings.Contains(out, openCodeHookLine) {
			t.Errorf("update --force wrote the plugin without saying so:\n%s", out)
		}
	})

	t.Run("retired with the platform", func(t *testing.T) {
		init(t, "opencode")
		out, err := update(t, "--platform", "codex")
		if err != nil {
			t.Fatalf("update --platform codex: %v", err)
		}
		if strings.Contains(out, openCodeHookLine) {
			t.Errorf("an update that retired the plugin announced it:\n%s", out)
		}
		if !strings.Contains(out, "- "+plugin+"\n") {
			t.Errorf("update should list the removed plugin:\n%s", out)
		}
	})

	// newlyInstalled is what a first install comes to, however it was
	// reached: the plugin on disk, its line said, and its entry in the
	// manifest.
	newlyInstalled := func(t *testing.T, out string) {
		t.Helper()
		if !strings.Contains(out, openCodeHookLine) {
			t.Errorf("update wrote the plugin without saying so:\n%s", out)
		}
		if !pathExists(t, cwd(t), plugin) {
			t.Error("update should have written the plugin")
		}
		if !slices.Contains(manifestPaths(readTestManifest(t, cwd(t))), plugin) {
			t.Errorf("the manifest should list %s", plugin)
		}
	}

	t.Run("opencode newly selected", func(t *testing.T) {
		init(t, "codex")
		out, err := update(t, "--platform", "opencode")
		if err != nil {
			t.Fatalf("update --platform opencode: %v", err)
		}
		newlyInstalled(t, out)
	})

	t.Run("a manifest that predates the plugin", func(t *testing.T) {
		init(t, "opencode")
		// Back to what a bonsai without the plugin leaves behind: the file
		// gone, and its entry gone from the manifest.
		if err := os.Remove(filepath.FromSlash(plugin)); err != nil {
			t.Fatal(err)
		}
		type file = struct {
			Path   string `json:"path"`
			SHA256 string `json:"sha256"`
		}
		m := readTestManifest(t, cwd(t))
		m.Files = slices.DeleteFunc(m.Files, func(f file) bool { return f.Path == plugin })
		data, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(".bonsai", "assets.json"), append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		if pathExists(t, cwd(t), plugin) {
			t.Fatal("the plugin is still on disk; the fixture is not an install that predates it")
		}
		if slices.Contains(manifestPaths(readTestManifest(t, cwd(t))), plugin) {
			t.Fatal("the manifest still lists the plugin; the fixture is not an install that predates it")
		}

		out, err := update(t)
		if err != nil {
			t.Fatalf("update: %v", err)
		}
		newlyInstalled(t, out)
	})
}
