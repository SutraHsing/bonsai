package assets

import (
	"reflect"
	"strings"
	"testing"
)

func TestParsePlatforms(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   []Platform
		err    string
	}{
		{"all", []string{"all"}, AllPlatforms, ""},
		{"mcode alone", []string{"mcode"}, []Platform{PlatformMCode}, ""},
		{"comma", []string{"opencode,codex"}, []Platform{PlatformOpenCode, PlatformCodex}, ""},
		{"repeated flags", []string{"codex", "opencode"}, []Platform{PlatformOpenCode, PlatformCodex}, ""},
		{"duplicates", []string{"opencode", "opencode,codex"}, []Platform{PlatformOpenCode, PlatformCodex}, ""},
		{"mcode duplicates collapse", []string{"mcode", "mcode,claude"}, []Platform{PlatformClaude, PlatformMCode}, ""},
		{"canonical order", []string{"mcode,zcode,claude,codex,opencode"}, AllPlatforms, ""},
		{"spaces and empty parts", []string{" claude , , codex "}, []Platform{PlatformClaude, PlatformCodex}, ""},
		{"unknown", []string{"opencode,mystery"}, nil, "mystery"},
		{"empty", nil, nil, "at least one"},
		{"blank", []string{"  "}, nil, "at least one"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePlatforms(tt.values)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("ParsePlatforms(%v) error = %v, want mention of %q", tt.values, err, tt.err)
				}
				for _, id := range []string{"claude", "opencode", "codex", "zcode", "mcode"} {
					if !strings.Contains(err.Error(), id) {
						t.Errorf("error %q should list valid platform ID %s", err, id)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsePlatforms(%v): %v", tt.values, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParsePlatforms(%v) = %v, want %v", tt.values, got, tt.want)
			}
		})
	}
}

func TestPlatformOf(t *testing.T) {
	tests := []struct {
		path string
		want Platform
		ok   bool
	}{
		{".claude/agents/bonsai-coder.md", PlatformClaude, true},
		{".opencode/agents/bonsai-coder.md", PlatformOpenCode, true},
		{".codex/agents/bonsai-coder.toml", PlatformCodex, true},
		{".zcode/agents/bonsai-coder.md", PlatformZCode, true},
		{".minimax/agents/bonsai-coder/agent.md", PlatformMCode, true},
		{".agents/skills/bonsai-code/SKILL.md", "", false},
		{"AGENTS.md", "", false},
		{".claude", "", false},
	}
	for _, tt := range tests {
		got, ok := PlatformOf(tt.path)
		if got != tt.want || ok != tt.ok {
			t.Errorf("PlatformOf(%q) = %q, %v; want %q, %v", tt.path, got, ok, tt.want, tt.ok)
		}
	}
}

func TestFilterFilesByPlatform(t *testing.T) {
	files := []File{
		{Path: ".agents/skills/a/SKILL.md"},
		{Path: ".claude/agents/a.md"},
		{Path: ".opencode/agents/a.md"},
		{Path: ".codex/agents/a.toml"},
		{Path: ".zcode/agents/a.md"},
		{Path: ".minimax/agents/a/agent.md"},
	}
	paths := func(fs []File) []string {
		var out []string
		for _, f := range fs {
			out = append(out, f.Path)
		}
		return out
	}

	if got := FilterFiles(files, nil); !reflect.DeepEqual(paths(got), paths(files)) {
		t.Errorf("FilterFiles(nil) = %v, want all files", paths(got))
	}
	if got := FilterFiles(files, []Platform{}); !reflect.DeepEqual(paths(got), paths(files)) {
		t.Errorf("FilterFiles(empty) = %v, want all files", paths(got))
	}
	want := []string{".agents/skills/a/SKILL.md", ".opencode/agents/a.md", ".codex/agents/a.toml"}
	if got := FilterFiles(files, []Platform{PlatformOpenCode, PlatformCodex}); !reflect.DeepEqual(paths(got), want) {
		t.Errorf("FilterFiles(opencode, codex) = %v, want %v", paths(got), want)
	}
	want = []string{".agents/skills/a/SKILL.md", ".claude/agents/a.md"}
	if got := FilterFiles(files, []Platform{PlatformClaude}); !reflect.DeepEqual(paths(got), want) {
		t.Errorf("FilterFiles(claude) = %v, want %v", paths(got), want)
	}
	want = []string{".agents/skills/a/SKILL.md", ".minimax/agents/a/agent.md"}
	if got := FilterFiles(files, []Platform{PlatformMCode}); !reflect.DeepEqual(paths(got), want) {
		t.Errorf("FilterFiles(mcode) = %v, want %v", paths(got), want)
	}
}

func TestReadManifestPlatforms(t *testing.T) {
	write := func(t *testing.T, dir, body string) {
		t.Helper()
		writeDisk(t, dir, ".bonsai/assets.json", body)
	}
	t.Run("missing defaults to claude", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, `{"version":"v1","harness":"","files":[]}`)
		m, err := readManifest(dir)
		if err != nil {
			t.Fatalf("readManifest: %v", err)
		}
		if want := []string{"claude"}; !reflect.DeepEqual(m.Platforms, want) {
			t.Errorf("Platforms = %v, want %v", m.Platforms, want)
		}
	})
	t.Run("empty list defaults to claude", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, `{"version":"v1","harness":"","platforms":[],"files":[]}`)
		m, err := readManifest(dir)
		if err != nil {
			t.Fatalf("readManifest: %v", err)
		}
		if want := []string{"claude"}; !reflect.DeepEqual(m.Platforms, want) {
			t.Errorf("Platforms = %v, want %v", m.Platforms, want)
		}
	})
	t.Run("unknown name errors", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, `{"version":"v1","harness":"","platforms":["claude","bogus"],"files":[]}`)
		_, err := readManifest(dir)
		if err == nil || !strings.Contains(err.Error(), "bogus") || !strings.Contains(err.Error(), "opencode") {
			t.Errorf("readManifest error = %v, want unknown platform with valid IDs", err)
		}
	})
	t.Run("duplicates collapse in canonical order", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, `{"version":"v1","harness":"","platforms":["mcode","zcode","opencode","opencode","claude"],"files":[]}`)
		m, err := readManifest(dir)
		if err != nil {
			t.Fatalf("readManifest: %v", err)
		}
		if want := []string{"claude", "opencode", "zcode", "mcode"}; !reflect.DeepEqual(m.Platforms, want) {
			t.Errorf("Platforms = %v, want %v", m.Platforms, want)
		}
	})
}
