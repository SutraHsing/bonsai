package assets

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRenderParseAgentFile(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want agentDef
		err  string
	}{
		{
			name: "valid",
			doc:  "---\nname: demo\ndescription: Does: things\nmodel: ignored\n---\n\nBody line.\n\n\n",
			want: agentDef{name: "demo", description: "Does: things", body: "Body line.\n"},
		},
		{
			name: "multi paragraph body",
			doc:  "---\nname: demo\ndescription: desc\n---\n\nFirst.\n\nSecond.\n",
			want: agentDef{name: "demo", description: "desc", body: "First.\n\nSecond.\n"},
		},
		{
			name: "missing frontmatter",
			doc:  "no frontmatter here\n",
			err:  "frontmatter",
		},
		{
			name: "no closing delimiter",
			doc:  "---\nname: demo\ndescription: desc\nbody\n",
			err:  "frontmatter",
		},
		{
			name: "missing name",
			doc:  "---\ndescription: desc\n---\nbody\n",
			err:  "name",
		},
		{
			name: "empty name",
			doc:  "---\nname:   \ndescription: desc\n---\nbody\n",
			err:  "name",
		},
		{
			name: "missing description",
			doc:  "---\nname: demo\n---\nbody\n",
			err:  "description",
		},
		{
			name: "empty description",
			doc:  "---\nname: demo\ndescription:\n---\nbody\n",
			err:  "description",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAgentFile([]byte(tt.doc))
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("parseAgentFile error = %v, want it to mention %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseAgentFile: %v", err)
			}
			if got != tt.want {
				t.Errorf("parseAgentFile = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRenderTomlString(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"plain", `"plain"`},
		{`say "hi"`, `"say \"hi\""`},
		{`a\b`, `"a\\b"`},
		{"line1\nline2", `"line1\nline2"`},
		{"tab\there", `"tab\there"`},
		{"cr\rhere", `"cr\rhere"`},
		{"ctl\x00\x1f\x7f", `"ctl\u0000\u001F\u007F"`},
	}
	for _, tt := range tests {
		if got := tomlString(tt.in); got != tt.want {
			t.Errorf("tomlString(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestRenderAgentFiles(t *testing.T) {
	const raw = "---\nname: demo\ndescription: Demo \"agent\"\nmodel: ignored\n---\n\nLine one.\nLine two.\n"
	set := fstest.MapFS{
		".claude/agents/demo.md":         mapFile(raw),
		".claude/agents/notes.txt":       mapFile("not markdown\n"),
		".claude/agents/sub/nested.md":   mapFile("---\nname: nested\ndescription: d\n---\nbody\n"),
		".claude/agents/another.file.md": mapFile("---\nname: other\ndescription: d\n---\nbody\n"),
	}

	got, err := RenderAgentFiles(set)
	if err != nil {
		t.Fatalf("RenderAgentFiles: %v", err)
	}
	// notes.txt is not .md; sub/nested.md is not a direct child; another.file.md
	// is a direct regular .md and belongs in the output.
	wantKeys := []string{
		".opencode/agents/demo.md",
		".codex/agents/demo.toml",
		".zcode/agents/demo.md",
		".minimax/agents/demo/agent.md",
		".opencode/agents/other.md",
		".codex/agents/other.toml",
		".zcode/agents/other.md",
		".minimax/agents/other/agent.md",
	}
	if len(got) != len(wantKeys) {
		t.Fatalf("RenderAgentFiles returned %d files, want %d: %v", len(got), len(wantKeys), keys(got))
	}
	for _, k := range wantKeys {
		if _, ok := got[k]; !ok {
			t.Errorf("missing rendered file %s", k)
		}
	}

	wantOpenCode := "---\nname: demo\ndescription: Demo \"agent\"\nmode: subagent\n---\n\nLine one.\nLine two.\n"
	if string(got[".opencode/agents/demo.md"]) != wantOpenCode {
		t.Errorf("opencode output =\n%s\nwant\n%s", got[".opencode/agents/demo.md"], wantOpenCode)
	}
	wantCodex := "name = \"demo\"\n" +
		"description = \"Demo \\\"agent\\\"\"\n" +
		"developer_instructions = \"Line one.\\nLine two.\\n\"\n"
	if string(got[".codex/agents/demo.toml"]) != wantCodex {
		t.Errorf("codex output =\n%s\nwant\n%s", got[".codex/agents/demo.toml"], wantCodex)
	}
	wantZCode := "---\nname: demo\ndescription: Demo \"agent\"\n---\n\nLine one.\nLine two.\n"
	if string(got[".zcode/agents/demo.md"]) != wantZCode {
		t.Errorf("zcode output = %q, want the filtered canonical definition %q", got[".zcode/agents/demo.md"], wantZCode)
	}
	wantMCode := "---\nname: demo\ndescription: 'Demo \"agent\"'\nx-mavis:\n  displayName: 'Demo'\n---\n\nLine one.\nLine two.\n"
	if string(got[".minimax/agents/demo/agent.md"]) != wantMCode {
		t.Errorf("mcode output =\n%s\nwant\n%s", got[".minimax/agents/demo/agent.md"], wantMCode)
	}

	// A CRLF checkout renders the generated formats with LF so the output is
	// byte-identical on every system; the zcode copy is the filtered
	// definition with LF too.
	crlf := strings.ReplaceAll(raw, "\n", "\r\n")
	crlfGot, err := RenderAgentFiles(fstest.MapFS{".claude/agents/demo.md": mapFile(crlf)})
	if err != nil {
		t.Fatalf("RenderAgentFiles(crlf): %v", err)
	}
	if string(crlfGot[".opencode/agents/demo.md"]) != wantOpenCode {
		t.Errorf("crlf opencode output = %q, want LF output %q", crlfGot[".opencode/agents/demo.md"], wantOpenCode)
	}
	if string(crlfGot[".codex/agents/demo.toml"]) != wantCodex {
		t.Errorf("crlf codex output = %q, want LF output %q", crlfGot[".codex/agents/demo.toml"], wantCodex)
	}
	if string(crlfGot[".minimax/agents/demo/agent.md"]) != wantMCode {
		t.Errorf("crlf mcode output = %q, want LF output %q", crlfGot[".minimax/agents/demo/agent.md"], wantMCode)
	}
	if string(crlfGot[".zcode/agents/demo.md"]) != wantZCode {
		t.Errorf("crlf zcode output = %q, want LF output %q", crlfGot[".zcode/agents/demo.md"], wantZCode)
	}

	empty, err := RenderAgentFiles(fstest.MapFS{})
	if err != nil {
		t.Fatalf("RenderAgentFiles(missing dir): %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("missing .claude/agents rendered %d files, want 0", len(empty))
	}
}

func TestEmbeddedAgentWhitelist(t *testing.T) {
	canonical := "---\n" +
		"# local platform settings\n" +
		"model: local-model\n" +
		"name: demo\n" +
		"thoughtLevel: high\n" +
		"description: Demo agent\n" +
		"injectAgentsMd: true\n" +
		"color: blue\n" +
		"x-mavis:\n" +
		"  displayName: Demo\n" +
		"  name: nested-ignored\n" +
		"unknown-field: value\n" +
		"---\n" +
		"\n" +
		"Line one.\n" +
		"\n" +
		"Line two.\n"
	want := "---\nname: demo\ndescription: Demo agent\n---\n\nLine one.\n\nLine two.\n"

	filtered, err := FilterAgentFile([]byte(canonical))
	if err != nil {
		t.Fatalf("FilterAgentFile: %v", err)
	}
	if string(filtered) != want {
		t.Errorf("FilterAgentFile =\n%s\nwant\n%s", filtered, want)
	}

	rendered, err := RenderAgentFiles(fstest.MapFS{".claude/agents/demo.md": mapFile(canonical)})
	if err != nil {
		t.Fatalf("RenderAgentFiles: %v", err)
	}
	if got := string(rendered[".zcode/agents/demo.md"]); got != want {
		t.Errorf(".zcode output = %q, want filtered definition %q", got, want)
	}
	for _, local := range []string{"model:", "thoughtLevel:", "injectAgentsMd:", "color:", "x-mavis:", "unknown-field:"} {
		if strings.Contains(string(rendered[".zcode/agents/demo.md"]), local) {
			t.Errorf(".zcode output retains local field %q", local)
		}
	}

	clean, err := RenderAgentFiles(fstest.MapFS{".claude/agents/demo.md": mapFile(want)})
	if err != nil {
		t.Fatalf("RenderAgentFiles(clean): %v", err)
	}
	for _, path := range []string{".opencode/agents/demo.md", ".codex/agents/demo.toml", ".minimax/agents/demo/agent.md"} {
		if string(rendered[path]) != string(clean[path]) {
			t.Errorf("%s changed with extra canonical frontmatter:\n%s\nwant\n%s", path, rendered[path], clean[path])
		}
	}

	t.Run("preserves allowed field order", func(t *testing.T) {
		in := "---\ndescription: Demo.\nmodel: local\nname: demo\n---\nBody.\n"
		want := "---\ndescription: Demo.\nname: demo\n---\nBody.\n"
		got, err := FilterAgentFile([]byte(in))
		if err != nil {
			t.Fatalf("FilterAgentFile: %v", err)
		}
		if string(got) != want {
			t.Errorf("FilterAgentFile = %q, want %q", got, want)
		}
	})

	t.Run("CRLF input becomes LF", func(t *testing.T) {
		crlf := strings.ReplaceAll(canonical, "\n", "\r\n")
		got, err := FilterAgentFile([]byte(crlf))
		if err != nil {
			t.Fatalf("FilterAgentFile: %v", err)
		}
		if string(got) != want {
			t.Errorf("FilterAgentFile = %q, want %q", got, want)
		}
		crlfRendered, err := RenderAgentFiles(fstest.MapFS{".claude/agents/demo.md": mapFile(crlf)})
		if err != nil {
			t.Fatalf("RenderAgentFiles(crlf): %v", err)
		}
		if string(crlfRendered[".zcode/agents/demo.md"]) != want {
			t.Errorf("crlf .zcode output = %q, want %q", crlfRendered[".zcode/agents/demo.md"], want)
		}
		for _, path := range []string{".opencode/agents/demo.md", ".codex/agents/demo.toml", ".minimax/agents/demo/agent.md"} {
			if string(crlfRendered[path]) != string(clean[path]) {
				t.Errorf("crlf %s = %q, want LF output %q", path, crlfRendered[path], clean[path])
			}
		}
	})

	t.Run("errors", func(t *testing.T) {
		tests := []struct {
			name string
			doc  string
			want string
		}{
			{"missing name", "---\ndescription: Demo.\nmodel: local\n---\nbody\n", "name"},
			{"empty name", "---\nname:   \ndescription: Demo.\n---\nbody\n", "name"},
			{"missing description", "---\nname: demo\nmodel: local\n---\nbody\n", "description"},
			{"empty description", "---\nname: demo\ndescription:\n---\nbody\n", "description"},
			{"unclosed frontmatter", "---\nname: demo\ndescription: Demo.\n", "frontmatter"},
			{"missing opening delimiter", "name: demo\ndescription: Demo.\n---\n", "frontmatter"},
			{"nonexact opening delimiter", "--- \nname: demo\ndescription: Demo.\n---\n", "frontmatter"},
			{"duplicate name", "---\nname: demo\nname: again\ndescription: Demo.\n---\nbody\n", "duplicate name"},
			{"duplicate description", "---\nname: demo\ndescription: Demo.\ndescription: Again.\n---\nbody\n", "duplicate description"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if _, err := FilterAgentFile([]byte(tt.doc)); err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("FilterAgentFile error = %v, want it to mention %q", err, tt.want)
				}
			})
		}
	})

	t.Run("render reports filter errors", func(t *testing.T) {
		_, err := RenderAgentFiles(fstest.MapFS{
			".claude/agents/bad.md": mapFile("---\ndescription: Demo.\n---\nbody\n"),
		})
		if err == nil || !strings.Contains(err.Error(), ".claude/agents/bad.md") || !strings.Contains(err.Error(), "name") {
			t.Errorf("RenderAgentFiles error = %v, want the path and missing name", err)
		}
	})
}

func TestRenderMCodeNames(t *testing.T) {
	if got := agentDisplayName("bonsai-doc-reviewer"); got != "Bonsai Doc Reviewer" {
		t.Errorf("agentDisplayName(bonsai-doc-reviewer) = %q, want Bonsai Doc Reviewer", got)
	}
	if got := yamlQuoted("It's: ok"); got != `'It''s: ok'` {
		t.Errorf("yamlQuoted(It's: ok) = %s, want 'It''s: ok'", got)
	}

	// A description carrying a single quote renders as a valid single-quoted
	// YAML scalar with the quote doubled.
	set := fstest.MapFS{
		".claude/agents/demo.md": mapFile("---\nname: demo\ndescription: It's: ok\n---\n\nBody.\n"),
	}
	got, err := RenderAgentFiles(set)
	if err != nil {
		t.Fatalf("RenderAgentFiles: %v", err)
	}
	want := "---\nname: demo\ndescription: 'It''s: ok'\nx-mavis:\n  displayName: 'Demo'\n---\n\nBody.\n"
	if string(got[".minimax/agents/demo/agent.md"]) != want {
		t.Errorf("mcode output =\n%s\nwant\n%s", got[".minimax/agents/demo/agent.md"], want)
	}
}

func keys(m map[string][]byte) []string {
	return slices.Collect(maps.Keys(m))
}
