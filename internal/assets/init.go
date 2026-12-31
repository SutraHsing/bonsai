package assets

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Link is one symlink init (re)creates: Path relative to the project root
// and Target relative to Path's directory, both slash-separated.
type Link struct {
	Path   string
	Target string
}

// Result reports one Init or Update pass, for the caller's summary output.
type Result struct {
	Files          []File     // version-managed asset files written (Init: the whole manifest; Update: the ones needing a write)
	Links          []Link     // skill symlinks under .claude/skills
	Agents         string     // what happened to AGENTS.md: created, appended, updated, unchanged, or skipped (Update conflict)
	CLAUDE         bool       // whether CLAUDE.md was linked to AGENTS.md (Init only)
	Removed        []string   // asset files Update deleted (retired and unmodified)
	Conflicts      []string   // paths Update left alone as differing from the baseline; --force overwrites
	HooksAdded     []Platform // platforms whose SessionStart hook this pass registered (Init: selected with a hook spec; Update: the entry appended)
	HookNotes      []string   // what to tell the user about the global hook switch in a hook config, one line each
	Platforms      []Platform // platforms installed (Init: selected; Update: effective)
	MCodeAgentsDir string     // <dataDir>/agents when this pass wrote MCode custom agents; empty otherwise
	StarterFiles   []string   // files of StarterSkill written (Init only)
	SkillsAdded    bool       // whether SkillsBlock was written into AGENTS.md (Init only)
}

// Init installs the workflow assets into dir, the target project root.
// There is deliberately no upward search for .bonsai — init is the command
// that establishes it here (task.FindRoot is the opposite).
//
// Writing order: .bonsai/tasks/, asset files, symlinks, StarterSkill and its
// link, AGENTS.md (harness block, then SkillsBlock), CLAUDE.md,
// the SessionStart hook entries in the selected platforms' configs
// (.claude/settings.json, .zcode/config.json, .minimax/hooks.json), and
// assets.json last so the manifest describes a fully written tree. OpenCode's
// hook is the asset file .opencode/plugins/bonsai.js, written with the other
// asset files. The hook configs are read and checked before the first write:
// one that is not the shape the hook needs is an error that leaves nothing
// half-installed.
// Init refuses to run over an existing install record: rerunning would
// rewrite user-modified assets without asking. bonsai update is the sync
// path for an installed project.
//
// MCode custom agents are written into MCode's user-level data directory as
// <dataDir>/agents/<name>/agent.md (resolved by mcodeDataDir) instead of dir;
// the manifest still records their logical .minimax/agents/... paths.
func Init(dir, version string, platforms []Platform) (Result, error) {
	var res Result

	if _, err := os.Stat(filepath.Join(dir, ".bonsai", "assets.json")); err == nil {
		return res, errors.New(".bonsai/assets.json exists; run bonsai update to sync installed assets (init would overwrite local edits)")
	} else if !errors.Is(err, os.ErrNotExist) {
		return res, err
	}

	platforms, err := canonicalPlatforms(platforms)
	if err != nil {
		return res, err
	}
	if len(platforms) == 0 {
		return res, errors.New("at least one platform is required")
	}

	specs := hookSpecs(platforms) // canonical order, claude before zcode before mcode
	configs := make([]*hookConfig, 0, len(specs))
	for _, spec := range specs { // read and checked before the first write
		c, err := readHookConfig(dir, spec)
		if err != nil {
			return res, err
		}
		configs = append(configs, c)
	}

	// MCode custom agents go to the user-level data directory: resolve it
	// before the first write so a failure leaves nothing half-installed.
	if hasPlatform(platforms, PlatformMCode) {
		dataDir, err := mcodeDataDir()
		if err != nil {
			return res, err
		}
		res.MCodeAgentsDir = filepath.Join(dataDir, "agents")
	}

	if err := os.MkdirAll(filepath.Join(dir, ".bonsai", "tasks"), 0o755); err != nil {
		return res, err
	}

	all, err := Manifest()
	if err != nil {
		return res, err
	}
	files := FilterFiles(all, platforms)
	fsys := FS()
	for _, f := range files {
		data, err := fs.ReadFile(fsys, f.Path)
		if err != nil {
			return res, err
		}
		path, err := assetPath(dir, f.Path)
		if err != nil {
			return res, err
		}
		if err := writeFile(path, data); err != nil {
			return res, err
		}
	}
	res.Files = files
	res.Platforms = platforms

	if hasPlatform(platforms, PlatformClaude) {
		links, err := linkSkills(dir)
		if err != nil {
			return res, err
		}
		res.Links = links
	}

	if res.StarterFiles, err = writeStarterSkill(dir); err != nil {
		return res, err
	}
	if hasPlatform(platforms, PlatformClaude) {
		links, err := linkStarterSkill(dir)
		if err != nil {
			return res, err
		}
		res.Links = append(res.Links, links...)
	}

	if res.Agents, err = applyHarnessBlock(dir); err != nil {
		return res, err
	}
	if res.SkillsAdded, err = addSkillsBlock(dir); err != nil {
		return res, err
	}
	if hasPlatform(platforms, PlatformClaude) {
		if res.CLAUDE, err = linkCLAUDE(dir); err != nil {
			return res, err
		}
	}

	var hooks []Platform
	for i, spec := range specs {
		registered, err := configs[i].register(dir)
		if err != nil {
			return res, err
		}
		res.HookNotes = append(res.HookNotes, registered.Notes...)
		hooks = append(hooks, spec.platform)
	}
	if len(hooks) > 0 {
		res.HooksAdded = slices.Clone(hooks)
	}
	if err := writeManifest(dir, version, sha256Hex([]byte(HarnessBlock())), platforms, hooks, files); err != nil {
		return res, err
	}
	return res, nil
}

// writeFile (re)writes path with the embedded content, creating parent
// directories as needed.
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// linkSkills (re)creates .claude/skills/<skill> as a relative symlink to the
// .agents copy, one per embedded skill — mirroring this repository's layout.
func linkSkills(dir string) ([]Link, error) {
	if err := os.MkdirAll(filepath.Join(dir, ".claude", "skills"), 0o755); err != nil {
		return nil, err
	}
	skills, err := fs.ReadDir(FS(), ".agents/skills")
	if err != nil {
		return nil, err
	}
	var links []Link
	for _, s := range skills {
		if !s.IsDir() {
			continue
		}
		rel := path.Join(".claude", "skills", s.Name())
		target := path.Join("..", "..", ".agents", "skills", s.Name())
		if err := ensureSymlink(filepath.Join(dir, filepath.FromSlash(rel)), target); err != nil {
			return nil, err
		}
		links = append(links, Link{Path: rel, Target: target})
	}
	return links, nil
}

// linkCLAUDE links CLAUDE.md to AGENTS.md when it is missing, so agents
// reading CLAUDE.md find the harness block. An existing CLAUDE.md — file or
// symlink — is never touched.
func linkCLAUDE(dir string) (bool, error) {
	path := filepath.Join(dir, "CLAUDE.md")
	if _, err := os.Lstat(path); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if err := os.Symlink("AGENTS.md", path); err != nil {
		return false, err
	}
	return true, nil
}

// applyHarnessBlock gives AGENTS.md its harness block: the file is created
// holding only the block when missing, the block is appended after the
// existing content when the marker is absent, and the file is left
// byte-identical when the marker is already there. Existing content is
// preserved verbatim either way.
func applyHarnessBlock(dir string) (string, error) {
	path := filepath.Join(dir, "AGENTS.md")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(path, []byte(HarnessBlock()), 0o644); err != nil {
			return "", err
		}
		return "created", nil
	}
	if err != nil {
		return "", err
	}
	if _, ok := HarnessSegment(data); ok {
		return "unchanged", nil
	}
	if err := writeFileKeepingMode(path, []byte(appendHarness(string(data), HarnessBlock()))); err != nil {
		return "", err
	}
	return "appended", nil
}

// appendHarness appends the harness block to an AGENTS.md body that lacks
// the marker, with the spacing rules of a markdown tail.
func appendHarness(content, harness string) string {
	switch {
	case content == "":
		return harness
	case strings.HasSuffix(content, "\n"):
		return content + "\n" + harness
	default:
		return content + "\n\n" + harness
	}
}

// writeFileKeepingMode overwrites path keeping its permissions when it
// exists (0o644 otherwise).
func writeFileKeepingMode(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	return os.WriteFile(path, data, mode)
}

// ensureSymlink (re)creates path as a symlink to target. A symlink, file,
// or empty directory in the way is replaced; a non-empty directory is
// reported rather than deleted.
func ensureSymlink(path, target string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("clearing %s for symlink: %w", path, err)
	}
	return os.Symlink(target, path)
}

// manifest is the .bonsai/assets.json schema (v2) — the baseline `bonsai
// update` diffs against. Harness is the hash of the harness segment the
// installer intended (the embedded block): a segment that never matched it
// conflicts on update instead of being overwritten. Hooks lists the platforms
// whose SessionStart hook is registered in their config — .claude/settings.json,
// .zcode/config.json, and .minimax/hooks.json are shared files edited in
// place, not whole-file assets, so they are not among Files; the record is
// what tells update the entry went missing.
// Symlinks are absent on purpose: init and update rebuild them, they are not
// versioned.
type manifest struct {
	Version   string   `json:"version"`
	Harness   string   `json:"harness"`
	Platforms []string `json:"platforms,omitempty"`
	Hooks     []string `json:"hooks,omitempty"`
	Files     []File   `json:"files"`
}

func writeManifest(dir, version, harness string, platforms, hooks []Platform, files []File) error {
	data, err := json.MarshalIndent(manifest{
		Version:   version,
		Harness:   harness,
		Platforms: platformNames(platforms),
		Hooks:     platformNames(hooks),
		Files:     files,
	}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(dir, ".bonsai", "assets.json"), data, 0o644)
}

// platformNames spells platforms out for the manifest, where an empty list
// is omitted.
func platformNames(platforms []Platform) []string {
	names := make([]string, len(platforms))
	for i, p := range platforms {
		names[i] = string(p)
	}
	return names
}
