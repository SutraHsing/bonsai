package assets

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// TestMain keeps this package's tests off the real ~/.minimax: every Init or
// Update that selects mcode writes user-level custom agents, so the default
// data directory points at a throwaway one. Tests that modify or assert the
// data directory still call isolateMCodeData (or set all three environment
// variables themselves) so they never depend on this one or on each other.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "bonsai-assets-mcode-*")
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

// mcodeAgentNames are the three agents rendered for MCode.
var mcodeAgentNames = []string{"bonsai-coder", "bonsai-doc-reviewer", "bonsai-reviewer"}

// mcodeAgentPath is the logical manifest path of one MCode custom agent.
func mcodeAgentPath(name string) string {
	return ".minimax/agents/" + name + "/agent.md"
}

// mcodeAgentLogicalPaths lists the three logical MCode agent paths in
// manifest path order.
func mcodeAgentLogicalPaths() []string {
	out := make([]string, len(mcodeAgentNames))
	for i, name := range mcodeAgentNames {
		out[i] = mcodeAgentPath(name)
	}
	return out
}

// readEmbeddedAgent reads one rendered MCode agent from the embedded tree.
func readEmbeddedAgent(t *testing.T, name string) []byte {
	t.Helper()
	data, err := fs.ReadFile(FS(), mcodeAgentPath(name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// initMCodeProject initializes a fresh project with its own isolated MCode
// data directory, returning both and the embedded manifest file list.
func initMCodeProject(t *testing.T, platforms []Platform) (project, dataDir string, files []File) {
	t.Helper()
	dataDir = isolateMCodeData(t)
	project = t.TempDir()
	if _, err := Init(project, "v1", platforms); err != nil {
		t.Fatalf("Init: %v", err)
	}
	var err error
	if files, err = Manifest(); err != nil {
		t.Fatal(err)
	}
	return project, dataDir, files
}

func TestMCodeDataDirPriority(t *testing.T) {
	t.Run("MINIMAX_DATA_DIR wins over MAVIS_DATA_DIR", func(t *testing.T) {
		d1, d2 := t.TempDir(), t.TempDir()
		t.Setenv("MINIMAX_DATA_DIR", d1)
		t.Setenv("MAVIS_DATA_DIR", d2)
		got, err := mcodeDataDir()
		if err != nil || got != d1 {
			t.Errorf("mcodeDataDir = %q, %v; want %q", got, err, d1)
		}
	})

	t.Run("trimmed value is used", func(t *testing.T) {
		t.Setenv("MINIMAX_DATA_DIR", "  /custom/mcode-data  ")
		t.Setenv("MAVIS_DATA_DIR", "")
		got, err := mcodeDataDir()
		if err != nil || got != "/custom/mcode-data" {
			t.Errorf("mcodeDataDir = %q, %v; want /custom/mcode-data", got, err)
		}
	})

	t.Run("whitespace MINIMAX_DATA_DIR falls to MAVIS_DATA_DIR", func(t *testing.T) {
		d2 := t.TempDir()
		t.Setenv("MINIMAX_DATA_DIR", "   ")
		t.Setenv("MAVIS_DATA_DIR", d2)
		got, err := mcodeDataDir()
		if err != nil || got != d2 {
			t.Errorf("mcodeDataDir = %q, %v; want %q", got, err, d2)
		}
	})

	t.Run("only MAVIS_DATA_DIR", func(t *testing.T) {
		d2 := t.TempDir()
		t.Setenv("MINIMAX_DATA_DIR", "")
		t.Setenv("MAVIS_DATA_DIR", d2)
		got, err := mcodeDataDir()
		if err != nil || got != d2 {
			t.Errorf("mcodeDataDir = %q, %v; want %q", got, err, d2)
		}
	})

	t.Run("default is HOME/.minimax", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("MINIMAX_DATA_DIR", "")
		t.Setenv("MAVIS_DATA_DIR", "")
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home) // os.UserHomeDir reads USERPROFILE on Windows
		got, err := mcodeDataDir()
		if want := filepath.Join(home, ".minimax"); err != nil || got != want {
			t.Errorf("mcodeDataDir = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("whitespace MAVIS_DATA_DIR falls to HOME/.minimax", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("MINIMAX_DATA_DIR", "")
		t.Setenv("MAVIS_DATA_DIR", "  ")
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home) // os.UserHomeDir reads USERPROFILE on Windows
		got, err := mcodeDataDir()
		if want := filepath.Join(home, ".minimax"); err != nil || got != want {
			t.Errorf("mcodeDataDir = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("unresolvable home names the MCode data directory", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("an empty HOME is not an error for os.UserHomeDir on Windows")
		}
		t.Setenv("MINIMAX_DATA_DIR", "")
		t.Setenv("MAVIS_DATA_DIR", "")
		t.Setenv("HOME", "")
		_, err := mcodeDataDir()
		if err == nil || !strings.Contains(err.Error(), "locating MCode data directory") {
			t.Errorf("mcodeDataDir error = %v, want mention of locating MCode data directory", err)
		}
	})
}

func TestAssetPath(t *testing.T) {
	dataDir := isolateMCodeData(t)
	project := t.TempDir()

	got, err := assetPath(project, ".minimax/agents/bonsai-coder/agent.md")
	if want := filepath.Join(dataDir, "agents", "bonsai-coder", "agent.md"); err != nil || got != want {
		t.Errorf("assetPath(mcode agent) = %q, %v; want %q", got, err, want)
	}
	got, err = assetPath(project, ".claude/agents/bonsai-coder.md")
	if want := filepath.Join(project, ".claude", "agents", "bonsai-coder.md"); err != nil || got != want {
		t.Errorf("assetPath(claude agent) = %q, %v; want %q", got, err, want)
	}
	// Only .minimax/agents/ is mapped, not all of .minimax/.
	got, err = assetPath(project, ".minimax/hooks.json")
	if want := filepath.Join(project, ".minimax", "hooks.json"); err != nil || got != want {
		t.Errorf("assetPath(.minimax/hooks.json) = %q, %v; want %q", got, err, want)
	}
}

func TestInitMCodeAgents(t *testing.T) {
	dataDir := isolateMCodeData(t)
	project := t.TempDir()
	res, err := Init(project, "vtest", []Platform{PlatformMCode})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if want := filepath.Join(dataDir, "agents"); res.MCodeAgentsDir != want {
		t.Errorf("res.MCodeAgentsDir = %q, want %q", res.MCodeAgentsDir, want)
	}
	for _, name := range mcodeAgentNames {
		dst := filepath.Join(dataDir, "agents", name, "agent.md")
		fi, err := os.Lstat(dst)
		if err != nil || !fi.Mode().IsRegular() {
			t.Errorf("%s should be a regular, non-symlink file: %v", dst, err)
			continue
		}
		got, err := os.ReadFile(dst)
		if err != nil {
			t.Fatal(err)
		}
		if want := readEmbeddedAgent(t, name); !bytes.Equal(got, want) {
			t.Errorf("%s differs from the embedded copy", dst)
		}
	}
	if _, err := os.Lstat(filepath.Join(project, ".minimax", "agents")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the project root should have no .minimax/agents, lstat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, MCodeConfig)); err != nil {
		t.Errorf("project hook config should exist: %v", err)
	}

	m := loadManifest(t, project)
	if got, want := m.Platforms, []string{"mcode"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}
	if got := filePaths(res.Files); !reflect.DeepEqual(got, filePaths(m.Files)) {
		t.Errorf("res.Files = %v, want the manifest files %v", got, filePaths(m.Files))
	}
	embedded, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	if want := len(FilterFiles(embedded, []Platform{PlatformMCode})); len(m.Files) != want {
		t.Errorf("manifest lists %d files, want the %d embedded ones for MCode", len(m.Files), want)
	}
	installed := map[string]string{}
	for _, f := range m.Files {
		installed[f.Path] = f.SHA256
	}
	for _, name := range mcodeAgentNames {
		logical := mcodeAgentPath(name)
		sum, ok := installed[logical]
		if !ok {
			t.Errorf("manifest missing %s", logical)
			continue
		}
		data, err := os.ReadFile(filepath.Join(dataDir, "agents", name, "agent.md"))
		if err != nil {
			t.Fatal(err)
		}
		if sum != sha256Hex(data) {
			t.Errorf("manifest sha256 for %s does not match the installed file", logical)
		}
	}
}

func TestUpdateMCodeMissingReinstall(t *testing.T) {
	project, dataDir, files := initMCodeProject(t, []Platform{PlatformMCode})
	before := loadManifest(t, project)
	if err := os.RemoveAll(filepath.Join(dataDir, "agents")); err != nil {
		t.Fatal(err)
	}

	res, err := Update(project, "v2", FS(), files, HarnessBlock(), false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", res.Conflicts)
	}
	if got, want := filePaths(res.Files), mcodeAgentLogicalPaths(); !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %v, want %v", got, want)
	}
	if want := filepath.Join(dataDir, "agents"); res.MCodeAgentsDir != want {
		t.Errorf("res.MCodeAgentsDir = %q, want %q", res.MCodeAgentsDir, want)
	}
	for _, name := range mcodeAgentNames {
		dst := filepath.Join(dataDir, "agents", name, "agent.md")
		got, err := os.ReadFile(dst)
		if err != nil {
			t.Fatalf("reading %s: %v", dst, err)
		}
		if want := readEmbeddedAgent(t, name); !bytes.Equal(got, want) {
			t.Errorf("%s was not rebuilt from the embedded copy", dst)
		}
	}
	after := loadManifest(t, project)
	if !reflect.DeepEqual(after.Files, before.Files) {
		t.Errorf("manifest files changed:\nbefore %v\nafter  %v", before.Files, after.Files)
	}
	if !reflect.DeepEqual(after.Platforms, before.Platforms) {
		t.Errorf("manifest platforms = %v, want %v", after.Platforms, before.Platforms)
	}

	// A second pass has nothing left to do and prints nothing for MCode.
	res, err = Update(project, "v3", FS(), files, HarnessBlock(), false, nil)
	if err != nil {
		t.Fatalf("second Update: %v", err)
	}
	if len(res.Files) != 0 || len(res.Conflicts) != 0 || len(res.Removed) != 0 {
		t.Errorf("second pass reported Files=%v Conflicts=%v Removed=%v, want none", res.Files, res.Conflicts, res.Removed)
	}
	if res.MCodeAgentsDir != "" {
		t.Errorf("second pass res.MCodeAgentsDir = %q, want empty", res.MCodeAgentsDir)
	}
	for _, name := range mcodeAgentNames {
		dst := filepath.Join(dataDir, "agents", name, "agent.md")
		got, err := os.ReadFile(dst)
		if err != nil || !bytes.Equal(got, readEmbeddedAgent(t, name)) {
			t.Errorf("%s changed on the clean pass: %v", dst, err)
		}
	}
}

func TestUpdateMCodeModifiedConflictAndForce(t *testing.T) {
	project, dataDir, files := initMCodeProject(t, []Platform{PlatformMCode})
	edited := filepath.Join(dataDir, "agents", "bonsai-coder", "agent.md")
	original, err := os.ReadFile(edited)
	if err != nil {
		t.Fatal(err)
	}
	modified := append(bytes.Clone(original), "# local\n"...)
	if err := os.WriteFile(edited, modified, 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Update(project, "v2", FS(), files, HarnessBlock(), false, nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if want := []string{mcodeAgentPath("bonsai-coder")}; !reflect.DeepEqual(res.Conflicts, want) {
		t.Errorf("Conflicts = %v, want %v", res.Conflicts, want)
	}
	if len(res.Files) != 0 || res.MCodeAgentsDir != "" {
		t.Errorf("conflict pass wrote Files=%v MCodeAgentsDir=%q, want none", res.Files, res.MCodeAgentsDir)
	}
	if got, err := os.ReadFile(edited); err != nil || !bytes.Equal(got, modified) {
		t.Errorf("modified agent = %q (%v), want it kept", got, err)
	}

	res, err = Update(project, "v2", FS(), files, HarnessBlock(), true, nil)
	if err != nil {
		t.Fatalf("Update --force: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("force Conflicts = %v, want none", res.Conflicts)
	}
	if got, want := filePaths(res.Files), []string{mcodeAgentPath("bonsai-coder")}; !reflect.DeepEqual(got, want) {
		t.Errorf("force Files = %v, want %v", got, want)
	}
	if want := filepath.Join(dataDir, "agents"); res.MCodeAgentsDir != want {
		t.Errorf("force res.MCodeAgentsDir = %q, want %q", res.MCodeAgentsDir, want)
	}
	if got, err := os.ReadFile(edited); err != nil || !bytes.Equal(got, original) {
		t.Errorf("forced agent = %q (%v), want the embedded content back", got, err)
	}

	res, err = Update(project, "v3", FS(), files, HarnessBlock(), false, nil)
	if err != nil || len(res.Files) != 0 || len(res.Conflicts) != 0 || res.MCodeAgentsDir != "" {
		t.Errorf("clean pass after force = %+v, err %v; want no changes", res, err)
	}
}

func TestUpdateMCodeForeignAgentConflicts(t *testing.T) {
	project, dataDir, files := initMCodeProject(t, []Platform{PlatformClaude})
	reviewer := filepath.Join(dataDir, "agents", "bonsai-reviewer", "agent.md")
	if err := os.MkdirAll(filepath.Dir(reviewer), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(reviewer, []byte("foreign\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Update(project, "v2", FS(), files, HarnessBlock(), false, []Platform{PlatformClaude, PlatformMCode})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if want := []string{mcodeAgentPath("bonsai-reviewer")}; !reflect.DeepEqual(res.Conflicts, want) {
		t.Errorf("Conflicts = %v, want %v", res.Conflicts, want)
	}
	if got, err := os.ReadFile(reviewer); err != nil || string(got) != "foreign\n" {
		t.Errorf("foreign agent = %q (%v), want it kept", got, err)
	}
	if got, want := filePaths(res.Files), mcodeAgentLogicalPaths()[:2]; !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %v, want the two missing agents %v", got, want)
	}
	for _, name := range []string{"bonsai-coder", "bonsai-doc-reviewer"} {
		dst := filepath.Join(dataDir, "agents", name, "agent.md")
		got, err := os.ReadFile(dst)
		if err != nil || !bytes.Equal(got, readEmbeddedAgent(t, name)) {
			t.Errorf("%s = %q (%v), want the embedded copy", dst, got, err)
		}
	}
	m := loadManifest(t, project)
	if got, want := m.Platforms, []string{"claude", "mcode"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}

	res, err = Update(project, "v2", FS(), files, HarnessBlock(), true, nil)
	if err != nil {
		t.Fatalf("Update --force: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("force Conflicts = %v, want none", res.Conflicts)
	}
	if got, want := filePaths(res.Files), []string{mcodeAgentPath("bonsai-reviewer")}; !reflect.DeepEqual(got, want) {
		t.Errorf("force Files = %v, want %v", got, want)
	}
	if got, err := os.ReadFile(reviewer); err != nil || !bytes.Equal(got, readEmbeddedAgent(t, "bonsai-reviewer")) {
		t.Errorf("forced foreign agent = %q (%v), want the embedded copy", got, err)
	}
	res, err = Update(project, "v3", FS(), files, HarnessBlock(), false, nil)
	if err != nil || len(res.Files) != 0 || len(res.Conflicts) != 0 {
		t.Errorf("clean pass after force = %+v, err %v; want no changes", res, err)
	}
}

func TestUpdateMCodeDeselectLeavesFiles(t *testing.T) {
	project, dataDir, files := initMCodeProject(t, []Platform{PlatformMCode})
	editedName := "bonsai-coder"
	edited := filepath.Join(dataDir, "agents", editedName, "agent.md")
	original, err := os.ReadFile(edited)
	if err != nil {
		t.Fatal(err)
	}
	modified := append(bytes.Clone(original), "# local\n"...)
	if err := os.WriteFile(edited, modified, 0o644); err != nil {
		t.Fatal(err)
	}
	kept := map[string][]byte{}
	for _, name := range mcodeAgentNames {
		data, err := os.ReadFile(filepath.Join(dataDir, "agents", name, "agent.md"))
		if err != nil {
			t.Fatal(err)
		}
		kept[name] = data
	}

	res, err := Update(project, "v2", FS(), files, HarnessBlock(), false, []Platform{PlatformClaude})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", res.Conflicts)
	}
	for _, f := range res.Files {
		if strings.HasPrefix(f.Path, ".minimax/agents/") {
			t.Errorf("deselecting mcode wrote %s, want the agents left untracked", f.Path)
		}
	}
	for _, p := range res.Removed {
		if strings.HasPrefix(p, ".minimax/agents/") {
			t.Errorf("deselecting mcode removed %s, want the agents left in place", p)
		}
	}
	if res.MCodeAgentsDir != "" {
		t.Errorf("res.MCodeAgentsDir = %q, want empty", res.MCodeAgentsDir)
	}
	m := loadManifest(t, project)
	if got, want := m.Platforms, []string{"claude"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}
	for _, f := range m.Files {
		if strings.HasPrefix(f.Path, ".minimax/agents/") {
			t.Errorf("manifest still tracks %s after deselecting mcode", f.Path)
		}
	}
	if got, err := os.ReadFile(edited); err != nil || !bytes.Equal(got, modified) {
		t.Errorf("modified agent = %q (%v), want it kept as modified", got, err)
	}
	for _, name := range mcodeAgentNames {
		path := filepath.Join(dataDir, "agents", name, "agent.md")
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, kept[name]) {
			t.Errorf("%s = %q (%v), want it left in place", path, got, err)
		}
	}
	hooks, err := os.ReadFile(filepath.Join(project, MCodeConfig))
	if err == nil && strings.Contains(string(hooks), "bonsai hook session-start") {
		t.Errorf("%s still carries the bonsai hook entry after deselecting mcode:\n%s", MCodeConfig, hooks)
	}
}

func TestUpdateMCodeReselectUnmodified(t *testing.T) {
	project, dataDir, files := initMCodeProject(t, []Platform{PlatformMCode})
	if _, err := Update(project, "v2", FS(), files, HarnessBlock(), false, []Platform{PlatformClaude}); err != nil {
		t.Fatalf("deselect Update: %v", err)
	}
	res, err := Update(project, "v3", FS(), files, HarnessBlock(), false, []Platform{PlatformMCode})
	if err != nil {
		t.Fatalf("reselect Update: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", res.Conflicts)
	}
	if res.MCodeAgentsDir != "" {
		t.Errorf("res.MCodeAgentsDir = %q, want empty when the agents were already current", res.MCodeAgentsDir)
	}
	m := loadManifest(t, project)
	if got, want := m.Platforms, []string{"mcode"}; !reflect.DeepEqual(got, want) {
		t.Errorf("manifest platforms = %v, want %v", got, want)
	}
	paths := filePaths(m.Files)
	for _, logical := range mcodeAgentLogicalPaths() {
		if !slices.Contains(paths, logical) {
			t.Errorf("manifest after reselect missing %s: %v", logical, paths)
		}
	}
	for _, name := range mcodeAgentNames {
		path := filepath.Join(dataDir, "agents", name, "agent.md")
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, readEmbeddedAgent(t, name)) {
			t.Errorf("%s = %q (%v), want the untouched embedded copy", path, got, err)
		}
	}
}

func TestUpdateMCodeReselectModifiedConflicts(t *testing.T) {
	project, dataDir, files := initMCodeProject(t, []Platform{PlatformMCode})
	reviewer := filepath.Join(dataDir, "agents", "bonsai-reviewer", "agent.md")
	original, err := os.ReadFile(reviewer)
	if err != nil {
		t.Fatal(err)
	}
	modified := append(bytes.Clone(original), "# local\n"...)
	if err := os.WriteFile(reviewer, modified, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Update(project, "v2", FS(), files, HarnessBlock(), false, []Platform{PlatformClaude}); err != nil {
		t.Fatalf("deselect Update: %v", err)
	}

	res, err := Update(project, "v3", FS(), files, HarnessBlock(), false, []Platform{PlatformMCode})
	if err != nil {
		t.Fatalf("reselect Update: %v", err)
	}
	if want := []string{mcodeAgentPath("bonsai-reviewer")}; !reflect.DeepEqual(res.Conflicts, want) {
		t.Errorf("Conflicts = %v, want %v", res.Conflicts, want)
	}
	if got, err := os.ReadFile(reviewer); err != nil || !bytes.Equal(got, modified) {
		t.Errorf("modified agent = %q (%v), want it kept", got, err)
	}

	res, err = Update(project, "v3", FS(), files, HarnessBlock(), true, []Platform{PlatformMCode})
	if err != nil {
		t.Fatalf("reselect --force: %v", err)
	}
	if len(res.Conflicts) != 0 {
		t.Errorf("force Conflicts = %v, want none", res.Conflicts)
	}
	if got, want := filePaths(res.Files), []string{mcodeAgentPath("bonsai-reviewer")}; !reflect.DeepEqual(got, want) {
		t.Errorf("force Files = %v, want %v", got, want)
	}
	if want := filepath.Join(dataDir, "agents"); res.MCodeAgentsDir != want {
		t.Errorf("force res.MCodeAgentsDir = %q, want %q", res.MCodeAgentsDir, want)
	}
	if got, err := os.ReadFile(reviewer); err != nil || !bytes.Equal(got, original) {
		t.Errorf("forced agent = %q (%v), want the embedded content back", got, err)
	}
}

func TestInitMCodeMissingHomeWritesNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("an empty HOME is not an error for os.UserHomeDir on Windows")
	}
	t.Setenv("MINIMAX_DATA_DIR", "")
	t.Setenv("MAVIS_DATA_DIR", "")
	t.Setenv("HOME", "")
	project := t.TempDir()
	_, err := Init(project, "vtest", []Platform{PlatformMCode})
	if err == nil || !strings.Contains(err.Error(), "locating MCode data directory") {
		t.Fatalf("Init error = %v, want mention of locating MCode data directory", err)
	}
	if _, err := os.Lstat(filepath.Join(project, ".bonsai")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused Init should write nothing, lstat .bonsai err = %v", err)
	}
}

func TestUpdateMCodeMissingHomeWritesNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("an empty HOME is not an error for os.UserHomeDir on Windows")
	}
	project := t.TempDir()
	const keepOld = "keep v1\n"
	const keepNew = "keep v2\n"
	const agent = "---\nname: demo\n---\n"
	src := fstest.MapFS{
		".agents/skills/keep/SKILL.md":  mapFile(keepNew),
		".minimax/agents/demo/agent.md": mapFile(agent),
	}
	files := []File{
		{Path: ".agents/skills/keep/SKILL.md", SHA256: sha256Hex([]byte(keepNew))},
		{Path: ".minimax/agents/demo/agent.md", SHA256: sha256Hex([]byte(agent))},
	}
	writeDisk(t, project, ".agents/skills/keep/SKILL.md", keepOld)
	writePlatformBaseline(t, project, sha256Hex([]byte(newHarness)), []string{"mcode"}, []File{
		{Path: ".agents/skills/keep/SKILL.md", SHA256: sha256Hex([]byte(keepOld))},
	})
	writeDisk(t, project, "AGENTS.md", "# Mine\n\n"+newHarness)

	t.Setenv("MINIMAX_DATA_DIR", "")
	t.Setenv("MAVIS_DATA_DIR", "")
	t.Setenv("HOME", "")
	_, err := Update(project, "v2", src, files, newHarness, false, nil)
	if err == nil || !strings.Contains(err.Error(), "locating MCode data directory") {
		t.Fatalf("Update error = %v, want mention of locating MCode data directory", err)
	}
	if got := readDisk(t, project, ".agents/skills/keep/SKILL.md"); got != keepOld {
		t.Errorf("a refused Update wrote %q, want %q untouched (preflight must precede writes)", got, keepOld)
	}
	if _, err := os.Stat(filepath.Join(project, ".minimax", "agents")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused Update created a project .minimax/agents, stat err = %v", err)
	}
}
