// Package assets embeds the bonsai workflow assets that `bonsai init`
// installs into a project, and installs them. Most assets land under the
// project root; MCode custom agents — the .minimax/agents/... entries of the
// tree and manifest — are installed into MCode's user-level data directory
// instead (mcode.go), and update stops tracking them without deleting them
// when mcode is deselected.
//
// The canonical copies live at the repository root — the only place they
// are edited. SyncedDirs, SyncedFiles and StarterSkill name them, along with
// the harness block of AGENTS.md. The copies under tree/ and starter/ (and
// harness.md) are synced from the root by
//
//	go generate ./internal/assets
//
// and sync_test.go fails when the two sides drift. Copies under
// .claude/agents keep only the name and description frontmatter lines
// (FilterAgentFile), so platform-local fields stay out of tree/. Under
// .agents/skills, only a skill whose SKILL.md frontmatter carries
// DistributeTag is synced into tree/ and shipped; the rest stay in this
// repository for its own agents.
package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"strings"
)

//go:generate go run ./sync

//go:embed all:tree
var tree embed.FS

//go:embed harness.md
var harness string

// SyncedDirs are the repository-root directories whose canonical copies the
// generator syncs into tree/ and init installs. The .claude/skills symlinks
// are rebuilt by init rather than embedded, so they are not listed. The
// .claude/agents copies are filtered to name and description on the way in
// (FilterAgentFile).
var SyncedDirs = []string{
	".agents/skills",
	".claude/agents",
	".opencode/plugins",
}

// DistributeTag is the SKILL.md frontmatter line that marks a skill
// directory under .agents/skills as distributed: sync embeds it into
// tree/, so bonsai init ships it. A skill without the line stays in this
// repository for its own agents.
const DistributeTag = "bonsai-distribute: true"

// SkillDistributed reports whether a SKILL.md's frontmatter carries
// DistributeTag. Only the block from a first --- line to the next ---
// counts.
func SkillDistributed(skillMD []byte) bool {
	lines := strings.Split(string(skillMD), "\n")
	if len(lines) == 0 || strings.TrimSuffix(lines[0], "\r") != "---" {
		return false
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return false
	}
	for _, line := range lines[1:end] {
		if strings.TrimSpace(line) == DistributeTag {
			return true
		}
	}
	return false
}

// SyncedFiles are repository-root files that sync copies into tree/ at a
// different path: the root path is the key, the install path the value. init
// installs the license into .bonsai/, so a project that commits that
// directory carries it.
var SyncedFiles = map[string]string{
	"LICENSE": ".bonsai/LICENSE",
}

// OpenCodePlugin is the OpenCode 2 plugin that runs the SessionStart hook —
// that platform's stand-in for the hook config the others get, since OpenCode
// hooks are plugins. An asset file like the agents: init writes it, update
// syncs it, and cmd/bonsai names it in what they say about the hook.
const OpenCodePlugin = ".opencode/plugins/bonsai.js"

// FS returns the embedded assets keyed by target-project-relative paths.
func FS() fs.FS {
	sub, err := fs.Sub(tree, "tree")
	if err != nil {
		panic(err) // unreachable: tree/ is embedded
	}
	return sub
}

// File is one entry of the .bonsai/assets.json manifest.
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Manifest hashes every embedded asset file — exactly the files init
// writes, in path order.
func Manifest() ([]File, error) {
	var files []File
	err := fs.WalkDir(FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		sum, err := sha256File(FS(), path)
		if err != nil {
			return err
		}
		files = append(files, File{Path: path, SHA256: sum})
		return nil
	})
	return files, err
}

func sha256File(fsys fs.FS, path string) (string, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return "", err
	}
	return sha256Hex(data), nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// HarnessMarker is the AGENTS.md heading line that marks the harness block.
const HarnessMarker = "# Bonsai Workflow Instructions"

// HarnessBlock returns the harness block appended to AGENTS.md — the marker
// heading through end of file, synced from this repository's AGENTS.md.
func HarnessBlock() string { return harness }

// HarnessSegment carves the harness block out of a full AGENTS.md: the
// marker line through end of file. ok is false when the marker is absent.
// The marker counts only outside a fenced code block (a fenced mention is
// documentation, not the block) and tolerates a trailing carriage return,
// so a CRLF-converted file still reads as marked and reruns stay idempotent.
func HarnessSegment(agentsMD []byte) (string, bool) {
	lines := strings.Split(string(agentsMD), "\n")
	if i := unfencedLine(lines, HarnessMarker); i >= 0 {
		return strings.Join(lines[i:], "\n"), true
	}
	return "", false
}

// unfencedLine returns the index of the first line equal to want outside a
// fenced code block, a trailing carriage return aside, or -1.
func unfencedLine(lines []string, want string) int {
	fenced := false
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if !fenced && line == want {
			return i
		}
	}
	return -1
}
