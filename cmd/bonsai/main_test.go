package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SutraHsing/bonsai/internal/assets"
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
	dataDir := isolateMCodeData(t)
	t.Chdir(t.TempDir())

	out, err := captureStdout(t, func() error {
		return runInitWith([]string{"--platform", "all"}, strings.NewReader(""))
	})
	if err != nil {
		t.Fatalf("runInit: %v", err)
	}
	if !strings.Contains(out, ".bonsai/assets.json") {
		t.Errorf("output should name the manifest:\n%s", out)
	}
	if !strings.Contains(out, "version "+buildVersion()) {
		t.Errorf("output should report version %q:\n%s", buildVersion(), out)
	}
	if !strings.Contains(out, "platforms: claude, opencode, codex, zcode, mcode") {
		t.Errorf("output should report the selected platforms:\n%s", out)
	}
	if plat, restart := strings.Index(out, "platforms:"), strings.Index(out, "Restart"); plat < 0 || restart < 0 || plat > restart {
		t.Errorf("platforms line should come before the restart hint:\n%s", out)
	}
	if !strings.Contains(out, "MCode needs this project's hook turned on: Settings → Hooks → Project") {
		t.Errorf("all-platform init should carry the MCode trust line:\n%s", out)
	}
	if want := "MCode custom agents: " + filepath.Join(dataDir, "agents") + " (user-level, outside the project)"; !strings.Contains(out, want) {
		t.Errorf("all-platform init should name the user-level MCode agents directory %q:\n%s", want, out)
	}
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{".claude/settings.json", ".zcode/config.json", ".minimax/hooks.json"} {
		if !pathExists(t, dir, rel) {
			t.Errorf("all-platform init missing %s", rel)
		}
	}
	if m := readTestManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude", "zcode", "mcode"}) {
		t.Errorf("manifest hooks = %v, want [claude zcode mcode]", m.Hooks)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	last := lines[len(lines)-1]
	if !strings.Contains(strings.ToLower(last), "restart") || !strings.Contains(last, "/bonsai-start") {
		t.Errorf("last line %q should be the restart + /bonsai-start hint", last)
	}
}

func TestRunInitRejectsArgs(t *testing.T) {
	if err := runInitWith([]string{"stray"}, strings.NewReader("")); err == nil {
		t.Error("runInit should reject extra arguments")
	}
}

// TestRunInitGuard covers the guard message: a second init is refused with
// a pointer at update.
func TestRunInitGuard(t *testing.T) {
	isolateMCodeData(t)
	t.Chdir(t.TempDir())
	if err := run([]string{"init", "--platform", "all"}); err != nil {
		t.Fatalf("first init: %v", err)
	}
	err := run([]string{"init", "--platform", "all"})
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
	isolateMCodeData(t)
	t.Chdir(t.TempDir())
	if err := run([]string{"init", "--platform", "all"}); err != nil {
		t.Fatalf("init: %v", err)
	}
	edited := filepath.Join(".agents", "skills", "bonsai-start", "SKILL.md")
	editedLogical := ".agents/skills/bonsai-start/SKILL.md" // conflict reports name manifest paths in slash form
	if err := os.WriteFile(edited, []byte("local edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := captureStdout(t, func() error { return run([]string{"update"}) })
	var ec *exitError
	if !errors.As(err, &ec) || ec.code != 1 {
		t.Fatalf("update with a conflict = %v, want exit code 1", err)
	}
	if !strings.Contains(out, "conflict") || !strings.Contains(out, "--force") || !strings.Contains(out, editedLogical) {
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

type testManifest struct {
	Version   string   `json:"version"`
	Platforms []string `json:"platforms"`
	Hooks     []string `json:"hooks"`
	Files     []struct {
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
	} `json:"files"`
}

func readTestManifest(t *testing.T, dir string) testManifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".bonsai", "assets.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m testManifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("assets.json: %v", err)
	}
	return m
}

func manifestPaths(m testManifest) []string {
	out := make([]string, 0, len(m.Files))
	for _, f := range m.Files {
		out = append(out, f.Path)
	}
	return out
}

func pathExists(t *testing.T, dir, rel string) bool {
	t.Helper()
	_, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(rel)))
	if err == nil {
		return true
	}
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	t.Fatalf("lstat %s: %v", rel, err)
	return false
}

// TestRunInitPlatformFlags covers the non-interactive selection: comma list,
// repeated flags, and all.
func TestRunInitPlatformFlags(t *testing.T) {
	var firstFiles []string
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"comma", []string{"--platform", "opencode,codex"}},
		{"repeated", []string{"--platform", "opencode", "--platform", "codex"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			out, err := captureStdout(t, func() error {
				return runInitWith(tc.args, strings.NewReader(""))
			})
			if err != nil {
				t.Fatalf("runInit: %v", err)
			}
			if !strings.Contains(out, "platforms: opencode, codex") {
				t.Errorf("output should report the selected platforms:\n%s", out)
			}
			m := readTestManifest(t, dir)
			if want := []string{"opencode", "codex"}; !reflect.DeepEqual(m.Platforms, want) {
				t.Errorf("manifest platforms = %v, want %v", m.Platforms, want)
			}
			for _, rel := range []string{
				".agents/skills/bonsai-code/SKILL.md",
				".opencode/agents/bonsai-coder.md",
				".opencode/agents/bonsai-doc-reviewer.md",
				".opencode/agents/bonsai-reviewer.md",
				".opencode/plugins/bonsai.js",
				".codex/agents/bonsai-coder.toml",
				".codex/agents/bonsai-doc-reviewer.toml",
				".codex/agents/bonsai-reviewer.toml",
			} {
				if !pathExists(t, dir, rel) {
					t.Errorf("missing %s", rel)
				}
			}
			for _, rel := range []string{".claude", "CLAUDE.md", ".zcode", ".minimax"} {
				if pathExists(t, dir, rel) {
					t.Errorf("%s should not exist", rel)
				}
			}
			got := manifestPaths(m)
			for _, p := range got {
				if strings.HasPrefix(p, ".claude/") || strings.HasPrefix(p, ".zcode/") {
					t.Errorf("manifest lists unselected platform file %s", p)
				}
			}
			if firstFiles == nil {
				firstFiles = got
			} else if !reflect.DeepEqual(got, firstFiles) {
				t.Errorf("repeated flags manifest files = %v, want the comma form's %v", got, firstFiles)
			}
		})
	}

	t.Run("all", func(t *testing.T) {
		isolateMCodeData(t)
		dir := t.TempDir()
		t.Chdir(dir)
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "all"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("runInit: %v", err)
		}
		if !strings.Contains(out, "platforms: claude, opencode, codex, zcode, mcode") {
			t.Errorf("output should report all platforms:\n%s", out)
		}
		m := readTestManifest(t, dir)
		if want := []string{"claude", "opencode", "codex", "zcode", "mcode"}; !reflect.DeepEqual(m.Platforms, want) {
			t.Errorf("manifest platforms = %v, want %v", m.Platforms, want)
		}
		embedded, err := assets.Manifest()
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Files) != len(embedded) {
			t.Errorf("manifest lists %d files, want the %d embedded ones", len(m.Files), len(embedded))
		}
		if !pathExists(t, dir, "CLAUDE.md") || !pathExists(t, dir, ".zcode/agents/bonsai-coder.md") {
			t.Error("all should install CLAUDE.md and the zcode files")
		}
		if pathExists(t, dir, ".minimax/agents") {
			t.Error("all should install MCode custom agents in the user-level data directory, not under the project root")
		}
		for _, rel := range []string{".claude/settings.json", ".zcode/config.json", ".minimax/hooks.json"} {
			if !pathExists(t, dir, rel) {
				t.Errorf("all should register the hook in %s", rel)
			}
		}
		if want := []string{"claude", "zcode", "mcode"}; !reflect.DeepEqual(m.Hooks, want) {
			t.Errorf("manifest hooks = %v, want %v", m.Hooks, want)
		}
	})
}

func TestRunInitPlatformFlagInvalid(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	_, err := captureStdout(t, func() error {
		return runInitWith([]string{"--platform", "opencode,mystery"}, strings.NewReader(""))
	})
	if err == nil || !strings.Contains(err.Error(), "mystery") {
		t.Fatalf("error = %v, want the unknown platform named", err)
	}
	for _, id := range []string{"claude", "opencode", "codex", "zcode", "mcode"} {
		if !strings.Contains(err.Error(), id) {
			t.Errorf("error %q should list valid platform ID %s", err, id)
		}
	}
	if pathExists(t, dir, ".bonsai") {
		t.Error("invalid platform should not install anything")
	}
}

// TestRunInitMCodeAgentsLine covers the user-level MCode agents line and the
// isolation behind it: selecting mcode installs the agents under
// MINIMAX_DATA_DIR and prints the directory; a claude-only selection prints no
// such line and creates no agents directory there.
func TestRunInitMCodeAgentsLine(t *testing.T) {
	t.Run("mcode selected", func(t *testing.T) {
		dataDir := isolateMCodeData(t)
		dir := t.TempDir()
		t.Chdir(dir)
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "mcode"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("runInit: %v", err)
		}
		want := "MCode custom agents: " + filepath.Join(dataDir, "agents") + " (user-level, outside the project)"
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
		for _, name := range []string{"bonsai-coder", "bonsai-doc-reviewer", "bonsai-reviewer"} {
			p := filepath.Join(dataDir, "agents", name, "agent.md")
			if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() {
				t.Errorf("%s should be a regular file: %v", p, err)
			}
		}
		if pathExists(t, dir, ".minimax/agents") {
			t.Error("MCode custom agents should not be installed under the project root")
		}
	})

	t.Run("claude only", func(t *testing.T) {
		dataDir := isolateMCodeData(t)
		dir := t.TempDir()
		t.Chdir(dir)
		out, err := captureStdout(t, func() error {
			return runInitWith([]string{"--platform", "claude"}, strings.NewReader(""))
		})
		if err != nil {
			t.Fatalf("runInit: %v", err)
		}
		if strings.Contains(out, "MCode custom agents:") {
			t.Errorf("claude-only init should not name MCode custom agents:\n%s", out)
		}
		if _, err := os.Stat(filepath.Join(dataDir, "agents")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("claude-only init created %s, stat err = %v", filepath.Join(dataDir, "agents"), err)
		}
	})
}

// TestRunInitInteractive covers the prompt path: blank line selects all, a
// menu number or platform ID selects that platform, and input without a
// trailing newline still counts.
func TestRunInitInteractive(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		wantPlatforms []string
		wantOutput    []string
	}{
		{"empty line selects all", "\n", []string{"claude", "opencode", "codex", "zcode", "mcode"}, []string{"1) claude", "2) opencode", "5) mcode (MCode)", "Platforms [all]:"}},
		{"number selects opencode", "2\n", []string{"opencode"}, nil},
		{"number selects mcode", "5\n", []string{"mcode"}, nil},
		{"id selects opencode", "opencode\n", []string{"opencode"}, nil},
		{"no trailing newline", "2", []string{"opencode"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateMCodeData(t)
			dir := t.TempDir()
			t.Chdir(dir)
			out, err := captureStdout(t, func() error {
				return runInitWith(nil, strings.NewReader(tt.input))
			})
			if err != nil {
				t.Fatalf("runInit: %v", err)
			}
			for _, s := range tt.wantOutput {
				if !strings.Contains(out, s) {
					t.Errorf("output missing %q:\n%s", s, out)
				}
			}
			m := readTestManifest(t, dir)
			if !reflect.DeepEqual(m.Platforms, tt.wantPlatforms) {
				t.Errorf("manifest platforms = %v, want %v", m.Platforms, tt.wantPlatforms)
			}
			if tt.wantPlatforms[0] == "opencode" {
				if !pathExists(t, dir, ".opencode/agents/bonsai-coder.md") {
					t.Error("opencode selection should install its agents")
				}
				for _, rel := range []string{".claude", "CLAUDE.md", ".codex", ".zcode", ".minimax"} {
					if pathExists(t, dir, rel) {
						t.Errorf("%s should not exist for opencode only", rel)
					}
				}
			}
		})
	}
}

func TestRunInitInteractiveEOF(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	_, err := captureStdout(t, func() error {
		return runInitWith(nil, strings.NewReader(""))
	})
	if err == nil || !strings.Contains(err.Error(), "--platform") {
		t.Fatalf("error = %v, want a hint to pass --platform", err)
	}
	if err == nil || !strings.Contains(err.Error(), ",mcode") {
		t.Errorf("error = %v, want the valid platform list to include mcode", err)
	}
	if pathExists(t, dir, ".bonsai") {
		t.Error("empty stdin should not install anything")
	}

	// A line of separators only is no selection either.
	_, err = captureStdout(t, func() error {
		return runInitWith(nil, strings.NewReader(" , \n"))
	})
	if err == nil || !strings.Contains(err.Error(), ",mcode") {
		t.Errorf("separator-only input error = %v, want the no platform selected message naming mcode", err)
	}
	if pathExists(t, dir, ".bonsai") {
		t.Error("no selection should not install anything")
	}
}

// TestRunInitInteractiveOutOfRange pins the menu bounds: a number past the
// last platform names the range and every valid ID, mcode included.
func TestRunInitInteractiveOutOfRange(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	_, err := captureStdout(t, func() error {
		return runInitWith(nil, strings.NewReader("6\n"))
	})
	if err == nil || !strings.Contains(err.Error(), `invalid platform number "6"`) || !strings.Contains(err.Error(), "1-5") || !strings.Contains(err.Error(), "mcode") {
		t.Fatalf("error = %v, want the out-of-range message with 1-5 and mcode", err)
	}
	if pathExists(t, dir, ".bonsai") {
		t.Error("an invalid choice should not install anything")
	}
}

// TestRunUpdatePlatformChange covers changing platforms through update: a
// new platform's files appear, a removed platform's unmodified files go.
func TestRunUpdatePlatformChange(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if _, err := captureStdout(t, func() error {
		return runInitWith([]string{"--platform", "opencode"}, strings.NewReader(""))
	}); err != nil {
		t.Fatalf("init: %v", err)
	}

	out, err := captureStdout(t, func() error {
		return run([]string{"update", "--platform", "opencode,codex"})
	})
	if err != nil {
		t.Fatalf("update add: %v", err)
	}
	if !strings.Contains(out, "platforms: opencode, codex") {
		t.Errorf("update output should report the platforms:\n%s", out)
	}
	m := readTestManifest(t, dir)
	if want := []string{"opencode", "codex"}; !reflect.DeepEqual(m.Platforms, want) {
		t.Errorf("manifest platforms = %v, want %v", m.Platforms, want)
	}
	for _, rel := range []string{".codex/agents/bonsai-coder.toml", ".codex/agents/bonsai-reviewer.toml"} {
		if !pathExists(t, dir, rel) {
			t.Errorf("missing %s after platform add", rel)
		}
	}

	out, err = captureStdout(t, func() error { return run([]string{"update"}) })
	if err != nil {
		t.Fatalf("update without flag: %v", err)
	}
	if !strings.Contains(out, "platforms: opencode, codex") {
		t.Errorf("flagless update should follow the manifest platforms:\n%s", out)
	}

	out, err = captureStdout(t, func() error {
		return run([]string{"update", "--platform", "codex"})
	})
	if err != nil {
		t.Fatalf("update remove: %v", err)
	}
	if !strings.Contains(out, "platforms: codex") {
		t.Errorf("update output should report codex only:\n%s", out)
	}
	if !strings.Contains(out, "- .opencode/agents/bonsai-coder.md") {
		t.Errorf("update output should list the removed opencode file:\n%s", out)
	}
	m = readTestManifest(t, dir)
	if want := []string{"codex"}; !reflect.DeepEqual(m.Platforms, want) {
		t.Errorf("manifest platforms = %v, want %v", m.Platforms, want)
	}
	if pathExists(t, dir, ".opencode/agents/bonsai-coder.md") {
		t.Error("removed platform's unmodified file should be gone")
	}
	if !pathExists(t, dir, ".codex/agents/bonsai-coder.toml") {
		t.Error("kept platform's file should remain")
	}
}
