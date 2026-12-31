package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SutraHsing/bonsai/internal/assets"
)

func writeSyncFixture(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSyncFiltersEmbeddedAgents(t *testing.T) {
	root := t.TempDir()
	const canonical = "---\n" +
		"name: demo\n" +
		"description: Demo agent\n" +
		"model: local-model\n" +
		"thoughtLevel: high\n" +
		"injectAgentsMd: true\n" +
		"color: blue\n" +
		"x-mavis:\n" +
		"  displayName: Demo\n" +
		"unknown-key: value\n" +
		"---\n" +
		"\n" +
		"Body line.\n"
	const filtered = "---\nname: demo\ndescription: Demo agent\n---\n\nBody line.\n"

	writeSyncFixture(t, root, ".claude/agents/demo.md", canonical)
	writeSyncFixture(t, root, assets.StarterSkill+"/SKILL.md", "starter\n")
	writeSyncFixture(t, root, "LICENSE", "license\n")
	writeSyncFixture(t, root, "THIRD_PARTY_LICENSES.md", "third party\n")
	writeSyncFixture(t, root, "AGENTS.md", "# Mine\n\n"+assets.HarnessMarker+"\nfixture harness\n")
	for _, dir := range []string{".agents/skills", ".opencode/plugins", "internal/assets"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := syncTree(root); err != nil {
		t.Fatalf("syncTree: %v", err)
	}

	for _, rel := range []string{".claude/agents/demo.md", ".zcode/agents/demo.md"} {
		path := filepath.Join(root, "internal", "assets", "tree", filepath.FromSlash(rel))
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading embedded %s: %v", rel, err)
		}
		if string(got) != filtered {
			t.Errorf("embedded %s =\n%s\nwant\n%s", rel, got, filtered)
		}
		for _, local := range []string{"model:", "thoughtLevel:", "injectAgentsMd:", "color:", "x-mavis:", "unknown-key:"} {
			if strings.Contains(string(got), local) {
				t.Errorf("embedded %s retains local field %q", rel, local)
			}
		}
	}
}
