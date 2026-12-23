package assets

import (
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
	if string(got[".zcode/agents/demo.md"]) != raw {
		t.Errorf("zcode output = %q, want the raw canonical bytes", got[".zcode/agents/demo.md"])
	}
	wantMCode := "---\nname: demo\ndescription: 'Demo \"agent\"'\nx-mavis:\n  displayName: 'Demo'\n---\n\nLine one.\nLine two.\n"
	if string(got[".minimax/agents/demo/agent.md"]) != wantMCode {
		t.Errorf("mcode output =\n%s\nwant\n%s", got[".minimax/agents/demo/agent.md"], wantMCode)
	}

	// A CRLF checkout renders the generated formats with LF so the output is
	// byte-identical on every system; the zcode copy stays the raw bytes.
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
	if string(crlfGot[".zcode/agents/demo.md"]) != crlf {
		t.Errorf("crlf zcode output = %q, want the raw canonical bytes", crlfGot[".zcode/agents/demo.md"])
	}

	empty, err := RenderAgentFiles(fstest.MapFS{})
	if err != nil {
		t.Fatalf("RenderAgentFiles(missing dir): %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("missing .claude/agents rendered %d files, want 0", len(empty))
	}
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
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
