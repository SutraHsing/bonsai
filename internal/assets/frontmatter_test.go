package assets

import (
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

// yamlIndicators are the characters YAML reserves at the start of a plain
// scalar. A value beginning with one is no longer a plain scalar to a
// strict YAML parser. MCode canonical agents are the one exception to this
// guard's plain-scalar subset: their single-quoted scalars and nested
// x-mavis mapping are pinned byte for byte by TestRenderAgentFiles and
// TestRenderedAgentsMatchRoot, so frontmatterProblems skips that prefix.
const yamlIndicators = "-?:,[]{}#&*!|>'\"%@`"

// frontmatterProblems walks fsys and checks every SKILL.md and every *.md
// under an agents/ directory: the file starts with ---, the frontmatter ends
// at a --- line, every non-empty line is a single-line key: value plain
// scalar, and name and description are both present. A value carries no
// ": " (mapping indicator), no " #" (comment), and no leading YAML indicator
// character. The rules keep the shipped skills and agents inside the YAML
// subset every coding agent parses — MCode once dropped all five phase
// skills over a ": " in a description. MCode canonical agents
// (.minimax/agents/...) are skipped: they carry nested x-mavis: mappings and
// single-quoted scalars for MCode's strict YAML parser, and their exact
// format is pinned by TestRenderAgentFiles and TestRenderedAgentsMatchRoot
// rather than this universal subset. A clean set returns nil.
func frontmatterProblems(fsys fs.FS) []string {
	var problems []string
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if isMCodeAgent(path) {
			return nil // pinned by the MCode render tests, not this plain-scalar guard
		}
		isSkill := d.Name() == "SKILL.md"
		isAgent := strings.HasSuffix(path, ".md") && strings.Contains(path, "/agents/")
		if !isSkill && !isAgent {
			return nil
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			problems = append(problems, path+": "+err.Error())
			return nil
		}
		problems = append(problems, frontmatterFileProblems(path, string(data))...)
		return nil
	})
	if err != nil {
		problems = append(problems, err.Error())
	}
	return problems
}

// frontmatterFileProblems checks one inspected file's frontmatter and returns
// one problem string per violation. Frontmatter lines report their 1-based
// line number in the file.
func frontmatterFileProblems(path, content string) []string {
	lines := strings.Split(content, "\n")
	trimCR := func(i int) string { return strings.TrimSuffix(lines[i], "\r") }
	if trimCR(0) != "---" {
		return []string{path + ": does not start with ---"}
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if trimCR(i) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return []string{path + ": missing closing ---"}
	}
	var problems []string
	seen := map[string]bool{}
	for i := 1; i < end; i++ {
		line := trimCR(i)
		if strings.TrimSpace(line) == "" {
			continue
		}
		key, rest, ok := strings.Cut(line, ":")
		if !ok || key == "" || strings.TrimSpace(key) != key || strings.ContainsAny(key, " \t") || !strings.HasPrefix(rest, " ") {
			problems = append(problems, fmt.Sprintf("%s: frontmatter line %d: not key: value", path, i+1))
			continue
		}
		seen[key] = true
		value := strings.TrimSpace(rest)
		switch {
		case value == "":
			problems = append(problems, fmt.Sprintf("%s: frontmatter line %d: empty value", path, i+1))
		case strings.ContainsAny(value[:1], yamlIndicators):
			problems = append(problems, fmt.Sprintf("%s: frontmatter line %d: value starts with a YAML indicator", path, i+1))
		case strings.Contains(value, ": "):
			problems = append(problems, fmt.Sprintf("%s: frontmatter line %d: value contains ': '", path, i+1))
		case strings.Contains(value, " #"):
			problems = append(problems, fmt.Sprintf("%s: frontmatter line %d: value contains ' #'", path, i+1))
		}
	}
	for _, key := range []string{"name", "description"} {
		if !seen[key] {
			problems = append(problems, path+": frontmatter missing "+key)
		}
	}
	return problems
}

// TestShippedFrontmatterUniversalYAML runs the guard against the embedded
// assets as shipped, then against fixtures that break one rule each on an
// otherwise clean frontmatter — only the counterexamples show every rule
// bites.
func TestShippedFrontmatterUniversalYAML(t *testing.T) {
	t.Run("embedded assets", func(t *testing.T) {
		wantFrontmatterProblems(t, FS(), nil)
	})

	const (
		fmSkill      = ".agents/skills/demo/SKILL.md"
		fmAgent      = ".claude/agents/demo.md"
		fmMCodeAgent = ".minimax/agents/demo/agent.md"
	)
	tests := []struct {
		name string
		path string
		doc  string
		want []string
	}{
		{
			name: "colon space in value",
			path: fmSkill,
			doc:  "---\nname: demo\ndescription: Does the demo: then more.\n---\n",
			want: []string{fmSkill + ": frontmatter line 3: value contains ': '"},
		},
		{
			name: "comment marker in value",
			path: fmSkill,
			doc:  "---\nname: demo\ndescription: Does the demo # then more.\n---\n",
			want: []string{fmSkill + ": frontmatter line 3: value contains ' #'"},
		},
		{
			name: "value starts with a YAML indicator",
			path: fmSkill,
			doc:  "---\nname: demo\ndescription: \"Quoted description.\"\n---\n",
			want: []string{fmSkill + ": frontmatter line 3: value starts with a YAML indicator"},
		},
		{
			name: "missing closing delimiter",
			path: fmSkill,
			doc:  "---\nname: demo\ndescription: Does the demo.\n",
			want: []string{fmSkill + ": missing closing ---"},
		},
		{
			name: "missing opening delimiter",
			path: fmSkill,
			doc:  "name: demo\ndescription: Does the demo.\n---\n",
			want: []string{fmSkill + ": does not start with ---"},
		},
		{
			name: "missing description",
			path: fmSkill,
			doc:  "---\nname: demo\n---\n",
			want: []string{fmSkill + ": frontmatter missing description"},
		},
		{
			name: "missing name",
			path: fmSkill,
			doc:  "---\ndescription: Does the demo.\n---\n",
			want: []string{fmSkill + ": frontmatter missing name"},
		},
		{
			name: "empty value",
			path: fmSkill,
			doc:  "---\nname: demo\ndescription: \n---\n",
			want: []string{fmSkill + ": frontmatter line 3: empty value"},
		},
		{
			name: "continuation line",
			path: fmSkill,
			doc:  "---\nname: demo\ndescription: Does the demo.\n  and continues here.\n---\n",
			want: []string{fmSkill + ": frontmatter line 4: not key: value"},
		},
		{
			name: "agent markdown is inspected",
			path: fmAgent,
			doc:  "---\nname: demo\ndescription: Does the demo: then more.\n---\n",
			want: []string{fmAgent + ": frontmatter line 3: value contains ': '"},
		},
		{
			name: "MCode canonical agent is skipped",
			path: fmMCodeAgent,
			doc:  "---\nname: demo\ndescription: 'Demo: x'\nx-mavis:\n  displayName: 'Demo'\n---\n\nBody.\n",
			want: nil,
		},
		{
			name: "other markdown is skipped",
			path: "docs/notes.md",
			doc:  "no frontmatter here\n",
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantFrontmatterProblems(t, fstest.MapFS{tt.path: mapFile(tt.doc)}, tt.want)
		})
	}
}

func wantFrontmatterProblems(t *testing.T, fsys fs.FS, want []string) {
	t.Helper()
	if got := frontmatterProblems(fsys); !reflect.DeepEqual(got, want) {
		t.Errorf("frontmatterProblems = %q, want %q", got, want)
	}
}
