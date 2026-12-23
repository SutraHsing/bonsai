package assets

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"unicode"
)

// agentDef is a canonical .claude/agents/*.md file decomposed.
type agentDef struct {
	name        string
	description string
	body        string
}

// parseAgentFile reads a canonical agent Markdown file: YAML-style
// frontmatter delimited by --- lines carries name and description (the
// only keys read), and everything after the closing line is the body with
// blank lines trimmed and a single trailing newline kept.
func parseAgentFile(data []byte) (agentDef, error) {
	// A CRLF checkout renders to LF formats: generated agents must be
	// byte-identical on every system.
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if strings.TrimSuffix(lines[0], "\r") != "---" {
		return agentDef{}, errors.New("missing frontmatter: file does not start with ---")
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSuffix(lines[i], "\r") == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return agentDef{}, errors.New("missing frontmatter: no closing ---")
	}
	var def agentDef
	for _, line := range lines[1:end] {
		key, val, ok := strings.Cut(strings.TrimSuffix(line, "\r"), ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "name":
			def.name = strings.TrimSpace(val)
		case "description":
			def.description = strings.TrimSpace(val)
		}
	}
	if def.name == "" {
		return agentDef{}, errors.New("frontmatter missing name")
	}
	if def.description == "" {
		return agentDef{}, errors.New("frontmatter missing description")
	}
	def.body = trimBlankLines(strings.Join(lines[end+1:], "\n"))
	return def, nil
}

// trimBlankLines drops leading and trailing blank lines and ends a
// non-empty result with exactly one newline.
func trimBlankLines(body string) string {
	lines := strings.Split(body, "\n")
	start, end := 0, len(lines)
	for start < end && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	if start == end {
		return ""
	}
	return strings.Join(lines[start:end], "\n") + "\n"
}

// tomlString renders s as a single-line TOML basic string.
func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case r == '"':
			b.WriteString(`\"`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u%04X`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// yamlQuoted renders s as a YAML single-quoted scalar: single quotes are
// doubled and everything else is literal, so colons, double quotes,
// backslashes, and Unicode stay safe on one line.
func yamlQuoted(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// agentDisplayName derives the MCode display name from an agent name: each
// hyphen-separated part gets its first rune upper-cased and the parts are
// joined by spaces (bonsai-doc-reviewer -> Bonsai Doc Reviewer).
func agentDisplayName(name string) string {
	parts := strings.Split(name, "-")
	for i, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, " ")
}

// RenderAgentFiles renders every canonical agent under fsys's .claude/agents
// into the OpenCode, Codex, ZCode, and MCode layouts, keyed by tree-relative
// path. Only direct regular *.md files are read; a missing directory renders
// to an empty set.
func RenderAgentFiles(fsys fs.FS) (map[string][]byte, error) {
	out := map[string][]byte{}
	entries, err := fs.ReadDir(fsys, ".claude/agents")
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		path := ".claude/agents/" + e.Name()
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return nil, err
		}
		def, err := parseAgentFile(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		out[".opencode/agents/"+def.name+".md"] = []byte(fmt.Sprintf(
			"---\nname: %s\ndescription: %s\nmode: subagent\n---\n\n%s",
			def.name, def.description, def.body))
		out[".codex/agents/"+def.name+".toml"] = []byte(fmt.Sprintf(
			"name = %s\ndescription = %s\ndeveloper_instructions = %s\n",
			tomlString(def.name), tomlString(def.description), tomlString(def.body)))
		out[".zcode/agents/"+def.name+".md"] = data
		// MCode reads custom agents from its user-level data directory as
		// <name>/agent.md with a strict-YAML frontmatter; the manifest keeps
		// the logical path and init/update map it (see mcode.go).
		out[".minimax/agents/"+def.name+"/agent.md"] = []byte(fmt.Sprintf(
			"---\nname: %s\ndescription: %s\nx-mavis:\n  displayName: %s\n---\n\n%s",
			def.name, yamlQuoted(def.description), yamlQuoted(agentDisplayName(def.name)), def.body))
	}
	return out, nil
}
