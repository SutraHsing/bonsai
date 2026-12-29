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

// splitLFLines splits data into lines with CRLF normalized to LF: generated
// assets and merged agent files must be byte-identical on every system.
func splitLFLines(data []byte) []string {
	return strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
}

// trimCR tolerates a lone carriage return at the end of a line.
func trimCR(line string) string {
	return strings.TrimSuffix(line, "\r")
}

// frontmatterEnd returns the index of the closing --- line after the
// opening one, or -1 when there is none.
func frontmatterEnd(lines []string) int {
	for i := 1; i < len(lines); i++ {
		if trimCR(lines[i]) == "---" {
			return i
		}
	}
	return -1
}

// topLevelField splits a line that starts a top-level key: value field;
// indented lines and lines without a colon are not fields.
func topLevelField(line string) (key, value string, ok bool) {
	if line == "" || line[0] == ' ' || line[0] == '\t' {
		return "", "", false
	}
	rawKey, value, found := strings.Cut(line, ":")
	if !found {
		return "", "", false
	}
	return strings.TrimSpace(rawKey), value, true
}

// parseAgentFile reads a canonical agent Markdown file: YAML-style
// frontmatter delimited by --- lines carries name and description (the
// only keys read), and everything after the closing line is the body with
// blank lines trimmed and a single trailing newline kept.
func parseAgentFile(data []byte) (agentDef, error) {
	// A CRLF checkout renders to LF formats: generated agents must be
	// byte-identical on every system.
	lines := splitLFLines(data)
	if trimCR(lines[0]) != "---" {
		return agentDef{}, errors.New("missing frontmatter: file does not start with ---")
	}
	end := frontmatterEnd(lines)
	if end < 0 {
		return agentDef{}, errors.New("missing frontmatter: no closing ---")
	}
	var def agentDef
	for _, line := range lines[1:end] {
		key, val, ok := strings.Cut(trimCR(line), ":")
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

// FilterAgentFile returns the embedded form of a canonical agent file: the
// top-level name and description frontmatter lines in their original order,
// the closing --- line, and everything after it unchanged. Other frontmatter
// fields are local configuration for a platform or editor and stay out of
// the embedded assets. The result always uses LF.
func FilterAgentFile(data []byte) ([]byte, error) {
	lines := splitLFLines(data)
	if trimCR(lines[0]) != "---" {
		return nil, errors.New("missing frontmatter: file does not start with ---")
	}
	end := frontmatterEnd(lines)
	if end < 0 {
		return nil, errors.New("missing frontmatter: no closing ---")
	}
	var kept []string
	seenName, seenDescription := false, false
	for _, raw := range lines[1:end] {
		line := trimCR(raw)
		key, value, ok := topLevelField(line)
		if !ok {
			continue
		}
		switch key {
		case "name":
			if seenName {
				return nil, errors.New("frontmatter has duplicate name")
			}
			seenName = true
			if strings.TrimSpace(value) == "" {
				return nil, errors.New("frontmatter missing name")
			}
			kept = append(kept, line)
		case "description":
			if seenDescription {
				return nil, errors.New("frontmatter has duplicate description")
			}
			seenDescription = true
			if strings.TrimSpace(value) == "" {
				return nil, errors.New("frontmatter missing description")
			}
			kept = append(kept, line)
		}
	}
	if !seenName {
		return nil, errors.New("frontmatter missing name")
	}
	if !seenDescription {
		return nil, errors.New("frontmatter missing description")
	}
	out := "---\n" + strings.Join(kept, "\n") + "\n" + strings.Join(lines[end:], "\n")
	return []byte(out), nil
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
// to an empty set. Every platform consumes the filtered definition, so local
// frontmatter fields never reach an embedded agent file.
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
		filtered, err := FilterAgentFile(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		def, err := parseAgentFile(filtered)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		out[".opencode/agents/"+def.name+".md"] = fmt.Appendf(nil,
			"---\nname: %s\ndescription: %s\nmode: subagent\n---\n\n%s",
			def.name, def.description, def.body)
		out[".codex/agents/"+def.name+".toml"] = fmt.Appendf(nil,
			"name = %s\ndescription = %s\ndeveloper_instructions = %s\n",
			tomlString(def.name), tomlString(def.description), tomlString(def.body))
		// ZCode takes the filtered definition rather than the canonical bytes,
		// keeping local frontmatter fields out of the embedded tree.
		out[".zcode/agents/"+def.name+".md"] = filtered
		// MCode reads custom agents from its user-level data directory as
		// <name>/agent.md with a strict-YAML frontmatter; the manifest keeps
		// the logical path and init/update map it (see mcode.go).
		out[".minimax/agents/"+def.name+"/agent.md"] = fmt.Appendf(nil,
			"---\nname: %s\ndescription: %s\nx-mavis:\n  displayName: %s\n---\n\n%s",
			def.name, yamlQuoted(def.description), yamlQuoted(agentDisplayName(def.name)), def.body)
	}
	return out, nil
}
