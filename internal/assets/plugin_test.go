package assets

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// opencodePluginScenarios are the plugin harness's scenarios, one subtest
// each: the line through a session's turns and sessions, and the plugin
// keeping quiet — never throwing — with bonsai missing, slow, or
// unintelligible.
var opencodePluginScenarios = []string{
	"first-request",
	"tool-continuation",
	"new-turn",
	"no-user-message",
	"child-session",
	"fork-session",
	"two-sessions",
	"missing-bonsai",
	"unintelligible-output",
	"empty-line",
	"error-line",
	"timeout",
	"lookup-fails",
	"broken-event",
}

// opencodePluginHarness is the node program that runs the plugin under a
// stand-in for OpenCode, relative to this package directory, where go test
// runs.
const opencodePluginHarness = "testdata/opencode-plugin/harness.mjs"

// TestOpenCodePluginContract runs the embedded OpenCode plugin under node
// the way OpenCode loads it, one subtest per scenario. The plugin runs
// inside the user's OpenCode server, where a throw fails the whole model
// request — out of reach of these Go tests, which is what the harness is
// for. It needs node 22.15 or later for module.registerHooks, the mechanism
// OpenCode resolves @opencode/plugin with; without that, without node at
// all, or on Windows, the test is skipped.
func TestOpenCodePluginContract(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the plugin harness runs a sh script")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skipf("node is not on PATH: %v", err)
	}
	plugin, err := fs.ReadFile(FS(), OpenCodePlugin)
	if err != nil {
		t.Fatalf("reading the embedded %s: %v", OpenCodePlugin, err)
	}

	for _, scenario := range opencodePluginScenarios {
		t.Run(scenario, func(t *testing.T) {
			// Where `bonsai init` puts it, so the plugin finds the project
			// root from its own location.
			work := t.TempDir()
			path := filepath.Join(work, "project", filepath.FromSlash(OpenCodePlugin))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, plugin, 0o644); err != nil {
				t.Fatal(err)
			}
			out, status := runPluginHarness(t, node, path, work, scenario)
			if status == 3 {
				t.Skipf("this node cannot run the plugin harness:\n%s", out)
			}
			if status != 0 {
				t.Fatalf("the %s scenario failed (exit %d):\n%s", scenario, status, out)
			}
		})
	}
}

// runPluginHarness runs the harness on the plugin at path with work as its
// work directory, and returns what it printed with its exit status: 1 is a
// failed scenario and 3 a node without module.registerHooks. A harness that
// hangs is killed and reported with the status it was killed with.
func runPluginHarness(t *testing.T, node, path, work, scenario string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, opencodePluginHarness, path, work, scenario).CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	var exited *exec.ExitError
	if errors.As(err, &exited) {
		return string(out), exited.ExitCode()
	}
	t.Fatalf("running the plugin harness: %v\n%s", err, out)
	return "", 0
}

// otherHarnessEnv are the variables the hook reads to tell the other
// harnesses apart and to find their project root (task.SessionIdentity and
// runSessionStartHook's anchors). The plugin clears each of them from the
// hook's environment; the test pins that every one is named.
var otherHarnessEnv = []string{
	"CLAUDECODE",
	"CLAUDE_CODE_SESSION_ID",
	"CLAUDE_SESSION_ID",
	"ZCODE_SESSION_ID",
	"MCODE_APP_SCHEME",
	"MINIMAX_HOOKS_DIR",
	"MINIMAX_PROJECT_DIR",
	"CLAUDE_PROJECT_DIR",
}

// TestOpenCodePluginSource pins what the embedded OpenCode plugin says about
// itself, which no run of it shows: its id — what switches it off in
// opencode.json names it; the hook command it spawns, read off HookCommand
// so the plugin and the other platforms' entries cannot drift apart; the key
// it names the session by on the hook's stdin; and the other harnesses'
// variables it clears, counted as quoted names only — a bare name in a
// comment clears nothing — each exactly once.
func TestOpenCodePluginSource(t *testing.T) {
	data, err := fs.ReadFile(FS(), OpenCodePlugin)
	if err != nil {
		t.Fatalf("reading the embedded %s: %v", OpenCodePlugin, err)
	}
	src := string(data)

	if want := `id: "bonsai.session-start"`; !strings.Contains(src, want) {
		t.Errorf("the plugin lacks %q", want)
	}

	// spawn(<program>, [<arg>...]) with the parts as HookCommand spells them.
	parts := strings.Fields(HookCommand)
	if len(parts) < 2 {
		t.Fatalf("HookCommand %q is not a program with arguments", HookCommand)
	}
	quoted := make([]string, len(parts))
	for i, part := range parts {
		quoted[i] = strconv.Quote(part)
	}
	want := fmt.Sprintf("spawn(%s, [%s]", quoted[0], strings.Join(quoted[1:], ", "))
	if !strings.Contains(src, want) {
		t.Errorf("the plugin does not spawn HookCommand (%q) as %s", HookCommand, want)
	}

	if !strings.Contains(src, "session_id:") {
		t.Error("the plugin does not name the session by session_id on the hook's stdin")
	}

	for _, key := range otherHarnessEnv {
		if n := strings.Count(src, strconv.Quote(key)); n != 1 {
			t.Errorf("%s appears %d time(s) as a quoted name, want once", key, n)
		}
	}
}
