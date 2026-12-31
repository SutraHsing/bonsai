package assets

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// The starter content is what Init writes once and leaves to the user from
// then on: it is in neither FS nor Manifest, so Update never reads or writes it.

//go:embed all:starter
var starter embed.FS

// StarterSkill is the repository-root skill directory that sync copies into
// starter/ and Init installs at the same path.
const StarterSkill = ".agents/skills/readable-code"

// SkillsHeading is the AGENTS.md heading under which a project names the skills
// its workflow phases use.
const SkillsHeading = "## Skills"

// SkillsBlock is what Init writes under SkillsHeading.
const SkillsBlock = SkillsHeading + "\n\n" +
	"- `planning` (`bonsai-plan`), interview skill: `none`\n" +
	"- `coding` (self-coding or `bonsai-coder`) and `reviewing` (self-check or `bonsai-reviewer`), skills: `readable-code`\n"

// writeStarterSkill installs StarterSkill and returns the files it wrote. When
// anything is at that path already, the skill is the user's and nothing is
// written.
func writeStarterSkill(dir string) ([]string, error) {
	if exists, err := pathExists(filepath.Join(dir, filepath.FromSlash(StarterSkill))); err != nil || exists {
		return nil, err
	}
	var written []string
	err := fs.WalkDir(starter, path.Join("starter", StarterSkill), func(embedded string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(starter, embedded)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(embedded, "starter/")
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(rel)), data); err != nil {
			return err
		}
		written = append(written, rel)
		return nil
	})
	return written, err
}

// linkStarterSkill links StarterSkill under .claude/skills. Unlike linkSkills
// it never replaces what is already there, which may be the user's own skill.
func linkStarterSkill(dir string) ([]Link, error) {
	name := path.Base(StarterSkill)
	link := Link{
		Path:   path.Join(".claude", "skills", name),
		Target: path.Join("..", "..", StarterSkill),
	}
	file := filepath.Join(dir, filepath.FromSlash(link.Path))
	if exists, err := pathExists(file); err != nil || exists {
		return nil, err
	}
	if err := os.Symlink(link.Target, file); err != nil {
		return nil, err
	}
	return []Link{link}, nil
}

// addSkillsBlock writes SkillsBlock right above the harness block, which
// AGENTS.md must already hold. It reports false, leaving the file alone, when
// the user's part of the file already has a SkillsHeading.
func addSkillsBlock(dir string) (bool, error) {
	file := filepath.Join(dir, "AGENTS.md")
	data, err := os.ReadFile(file)
	if err != nil {
		return false, err
	}
	harnessBlock, ok := HarnessSegment(data)
	if !ok {
		// An unclosed code fence in the user's part hides the marker from
		// HarnessSegment; the block is then the one just appended at the end.
		harnessBlock = HarnessBlock()
	}
	own := strings.TrimSuffix(string(data), harnessBlock)
	if unfencedLine(strings.Split(own, "\n"), SkillsHeading) >= 0 {
		return false, nil
	}
	if own != "" {
		own = strings.TrimRight(own, "\r\n") + "\n\n"
	}
	if err := writeFileKeepingMode(file, []byte(own+SkillsBlock+"\n"+harnessBlock)); err != nil {
		return false, err
	}
	return true, nil
}

func pathExists(file string) (bool, error) {
	_, err := os.Lstat(file)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
