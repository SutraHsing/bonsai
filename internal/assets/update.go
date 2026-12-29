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

// Update syncs a previously initialized project (dir) to the asset set of
// the running binary, given the set as src/files/harness — cmd passes the
// embedded copies, tests an injected fake. The only comparison anchor is the
// local .bonsai/assets.json baseline; intermediate manifests never
// participate, so skipping versions updates correctly (dpkg conffiles
// logic). Per file: disk still at the baseline hash → user-unmodified →
// overwritten; anything else → conflict kept in place unless force. Files
// new to this binary are installed; baseline files the set retired are
// deleted when unmodified. The AGENTS.md harness block gets the same
// treatment via its recorded hash, spliced in without touching the bytes
// around it. assets.json is rewritten to describe the intended new state:
// synced files stop looking modified and conflicted live files keep
// conflicting until forced or brought to the new content. A retired file kept
// on conflict stays in the manifest at its baseline hash, so later runs keep
// reporting it — and --force removes it — until resolved.
//
// Installed agent files are updated field by field instead of by whole-file
// hash: Bonsai owns name, description and the instruction body (Codex's
// developer_instructions), while other frontmatter or TOML lines belong to
// the user's local configuration. Merge replaces the managed fields in
// place, keeps every other line, and writes nothing when the result already
// matches the disk. A file that does not parse as its agent format falls
// back to the whole-file rule above, and --force still writes the full
// embedded file, discarding local extra fields.
//
// MCode custom agents (.minimax/agents/... logical paths) are the exception:
// they install into MCode's user-level data directory (mcode.go) rather than
// under dir. A missing agent there is reinstalled, not reported as a deletion;
// a deselected one stops being tracked but is left on disk, since the same
// files are shared by every Bonsai project on the machine.
//
// The SessionStart hook is registered in each selected platform's config
// (.claude/settings.json, .zcode/config.json, .minimax/hooks.json): shared
// configs edited in place, not whole-file assets, so they are neither hashed
// nor among the files. The manifest's hooks list is what tells update an
// entry went missing — removed by hand, it is a conflict kept unregistered
// until forced, like a kept file, and the record stays for as long.
// Deselecting a platform takes its entry back out. Every hook config is read
// and checked before the first write.
func Update(dir, version string, src fs.FS, files []File, harness string, force bool, platforms []Platform) (Result, error) {
	var res Result

	base, err := readManifest(dir)
	if err != nil {
		return res, err
	}
	baseSHA := map[string]string{}
	for _, f := range base.Files {
		baseSHA[f.Path] = f.SHA256
	}

	effective := make([]Platform, 0, len(base.Platforms))
	for _, p := range base.Platforms {
		effective = append(effective, Platform(p))
	}
	if len(platforms) > 0 {
		if effective, err = canonicalPlatforms(platforms); err != nil {
			return res, err
		}
	}
	res.Platforms = effective
	live := FilterFiles(files, effective)

	// MCode custom agents live in the user-level data directory, so resolve
	// it before the first write — a failure there leaves nothing half done.
	var mcodeData string
	for _, f := range live {
		if isMCodeAgent(f.Path) {
			dataDir, err := mcodeDataDir()
			if err != nil {
				return res, err
			}
			mcodeData = dataDir
			break
		}
	}

	// Every platform whose hook is selected or was recorded gets its config
	// read and checked up front, before anything is written.
	type hookPlan struct {
		spec     hookSpec
		config   *hookConfig
		hooked   bool
		recorded bool
	}
	var plans []hookPlan
	for _, p := range AllPlatforms {
		spec, ok := hookSpecFor(p)
		if !ok {
			continue
		}
		hooked := hasPlatform(effective, p)
		recorded := slices.Contains(base.Hooks, string(p))
		if !hooked && !recorded {
			continue
		}
		c, err := readHookConfig(dir, spec)
		if err != nil {
			return res, err
		}
		plans = append(plans, hookPlan{spec: spec, config: c, hooked: hooked, recorded: recorded})
	}

	liveSet := map[string]bool{}
	for _, f := range live {
		liveSet[f.Path] = true
		path, err := assetPath(dir, f.Path)
		if err != nil {
			return res, err
		}
		disk, err := fileSHA(path)
		if err != nil {
			return res, err
		}
		if disk == f.SHA256 {
			continue // already current
		}
		// Existing agent files carry local configuration beside the fields
		// Bonsai owns, so merge the managed fields first and keep the rest of
		// the file. A file that does not parse falls through to the whole-file
		// baseline rule below.
		if !force && disk != "" && isAgentAsset(f.Path) {
			diskData, err := os.ReadFile(path)
			if err != nil {
				return res, err
			}
			embedded, err := fs.ReadFile(src, f.Path)
			if err != nil {
				return res, err
			}
			if merged, ok := mergeAgent(f.Path, diskData, embedded); ok {
				if sha256Hex(merged) == disk {
					continue // merged result already on disk
				}
				if err := writeFile(path, merged); err != nil {
					return res, err
				}
				res.Files = append(res.Files, f)
				if isMCodeAgent(f.Path) {
					res.MCodeAgentsDir = filepath.Join(mcodeData, "agents")
				}
				continue
			}
		}
		// MCode custom agents are user-level and shared across projects: a
		// missing file means this machine has not installed them yet, so it
		// is written rather than reported as a local deletion.
		missingMCode := disk == "" && isMCodeAgent(f.Path)
		if !force && disk != baseSHA[f.Path] && !missingMCode {
			// Not provably ours to overwrite: locally modified, deleted, or
			// an unknown file sitting at a managed path.
			res.Conflicts = append(res.Conflicts, f.Path)
			continue
		}
		data, err := fs.ReadFile(src, f.Path)
		if err != nil {
			return res, err
		}
		if err := writeFile(path, data); err != nil {
			return res, err
		}
		res.Files = append(res.Files, f)
		if isMCodeAgent(f.Path) {
			res.MCodeAgentsDir = filepath.Join(mcodeData, "agents")
		}
	}

	var carried []File
	for _, f := range base.Files {
		if liveSet[f.Path] {
			continue // still live
		}
		if isMCodeAgent(f.Path) {
			// User-level and shared by every Bonsai project: deselecting
			// mcode stops tracking the file and leaves it on disk.
			continue
		}
		path, err := assetPath(dir, f.Path)
		if err != nil {
			return res, err
		}
		disk, err := fileSHA(path)
		if err != nil {
			return res, err
		}
		if disk == "" {
			continue // already gone
		}
		if disk != f.SHA256 && !force {
			res.Conflicts = append(res.Conflicts, f.Path) // keep the modified copy
			carried = append(carried, f)                  // ...and its baseline entry
			continue
		}
		if err := os.Remove(path); err != nil {
			return res, err
		}
		removeDirIfEmpty(filepath.Dir(path))
		res.Removed = append(res.Removed, f.Path)
	}

	if hasPlatform(effective, PlatformClaude) {
		links, err := updateLinks(dir, src, base.Files)
		if err != nil {
			return res, err
		}
		res.Links = links
	} else if err := cleanupClaudeLinks(dir); err != nil {
		return res, err
	}

	action, conflict, err := syncHarness(dir, base.Harness, harness, force)
	if err != nil {
		return res, err
	}
	res.Agents = action
	if conflict {
		res.Conflicts = append(res.Conflicts, "AGENTS.md")
	}

	var hooks []Platform
	for _, plan := range plans {
		hook := plan.config
		switch {
		case !plan.hooked: // recorded, no longer selected: the entry goes
			_, err = hook.unregister(dir)
		case !hook.hasHook() && plan.recorded && !force:
			// Removed by hand since the last pass: put back only under
			// --force, the record staying so it is reported until then.
			res.Conflicts = append(res.Conflicts, plan.spec.file)
		default: // there already, newly adopted, or forced back
			var registered HookResult
			if registered, err = hook.register(dir); err == nil {
				res.HookNotes = append(res.HookNotes, registered.Notes...)
				if registered.Added {
					res.HooksAdded = append(res.HooksAdded, plan.spec.platform)
				}
			}
		}
		if err != nil {
			return res, err
		}
		if plan.hooked {
			hooks = append(hooks, plan.spec.platform)
		}
	}

	next := append(slices.Clone(live), carried...)
	if err := writeManifest(dir, version, sha256Hex([]byte(harness)), effective, hooks, next); err != nil {
		return res, err
	}
	return res, nil
}

// isAgentAsset reports whether path is an installed agent definition whose
// managed fields can be merged into the local file; every other asset keeps
// whole-file updates.
func isAgentAsset(path string) bool {
	return isMarkdownAgentAsset(path) || isCodexAgentAsset(path)
}

// isMarkdownAgentAsset reports whether path is one of the Markdown agent
// files: Claude, OpenCode, ZCode, or MCode's <name>/agent.md.
func isMarkdownAgentAsset(path string) bool {
	for _, prefix := range []string{".claude/agents/", ".opencode/agents/", ".zcode/agents/"} {
		if rest, ok := strings.CutPrefix(path, prefix); ok {
			name, ok := strings.CutSuffix(rest, ".md")
			return ok && name != "" && !strings.Contains(name, "/")
		}
	}
	rest, ok := strings.CutPrefix(path, MCodeAgentsPrefix)
	if !ok {
		return false
	}
	name, ok := strings.CutSuffix(rest, "/agent.md")
	return ok && name != "" && !strings.Contains(name, "/")
}

// isCodexAgentAsset reports whether path is a Codex TOML agent file.
func isCodexAgentAsset(path string) bool {
	rest, ok := strings.CutPrefix(path, ".codex/agents/")
	if !ok {
		return false
	}
	name, ok := strings.CutSuffix(rest, ".toml")
	return ok && name != "" && !strings.Contains(name, "/")
}

// mergeAgent replaces the fields bonsai manages in an installed agent file
// with the embedded definition, keeping every other line. ok is false when
// the disk file does not parse as its agent format, leaving the caller to
// fall back to the whole-file rule.
func mergeAgent(path string, disk, embedded []byte) ([]byte, bool) {
	switch {
	case isCodexAgentAsset(path):
		return mergeCodexAgent(disk, embedded)
	case isMarkdownAgentAsset(path):
		return mergeMarkdownAgent(disk, embedded)
	}
	return nil, false
}

// mergeMarkdownAgent replaces the disk frontmatter's top-level name and
// description lines with the embedded raw lines at their original positions,
// and takes the closing --- line and everything after it (the instruction
// body) from the embedded file. Other disk frontmatter lines stay verbatim.
// A disk frontmatter lacking either managed key, repeating one, or without
// exact --- delimiters is not recognized.
func mergeMarkdownAgent(disk, embedded []byte) ([]byte, bool) {
	diskLines := splitLFLines(disk)
	if trimCR(diskLines[0]) != "---" {
		return nil, false
	}
	end := frontmatterEnd(diskLines)
	if end < 0 {
		return nil, false
	}

	embeddedLines := splitLFLines(embedded)
	if trimCR(embeddedLines[0]) != "---" {
		return nil, false
	}
	embeddedEnd := frontmatterEnd(embeddedLines)
	if embeddedEnd < 0 {
		return nil, false
	}
	var embeddedName, embeddedDescription string
	for _, raw := range embeddedLines[1:embeddedEnd] {
		line := trimCR(raw)
		key, value, ok := topLevelField(line)
		if !ok {
			continue
		}
		switch key {
		case "name":
			if embeddedName != "" || strings.TrimSpace(value) == "" {
				return nil, false
			}
			embeddedName = line
		case "description":
			if embeddedDescription != "" || strings.TrimSpace(value) == "" {
				return nil, false
			}
			embeddedDescription = line
		}
	}
	if embeddedName == "" || embeddedDescription == "" {
		return nil, false
	}

	seenName, seenDescription := false, false
	out := make([]string, 0, len(diskLines))
	out = append(out, "---")
	for _, raw := range diskLines[1:end] {
		line := trimCR(raw)
		key, _, ok := topLevelField(line)
		if ok {
			switch key {
			case "name":
				if seenName {
					return nil, false
				}
				seenName = true
				line = embeddedName
			case "description":
				if seenDescription {
					return nil, false
				}
				seenDescription = true
				line = embeddedDescription
			}
		}
		out = append(out, line)
	}
	if !seenName || !seenDescription {
		return nil, false
	}
	out = append(out, embeddedLines[embeddedEnd:]...)
	return []byte(strings.Join(out, "\n")), true
}

var codexManagedKeys = []string{"name", "description", "developer_instructions"}

// mergeCodexAgent replaces the three managed top-level assignments in the
// disk TOML with the embedded raw lines, keeping every other line. Before
// the first table header the disk may hold only blank lines, comments and
// simple assignments, with each managed key exactly once; anything else is
// not recognized as an agent definition.
func mergeCodexAgent(disk, embedded []byte) ([]byte, bool) {
	managed := map[string]string{}
	for _, raw := range splitLFLines(embedded) {
		line := trimCR(raw)
		if strings.HasPrefix(strings.TrimSpace(line), "[") {
			break
		}
		key, ok := simpleTOMLAssignment(line)
		if !ok || !slices.Contains(codexManagedKeys, key) {
			continue
		}
		if _, duplicate := managed[key]; duplicate {
			return nil, false
		}
		managed[key] = line
	}
	for _, key := range codexManagedKeys {
		if _, ok := managed[key]; !ok {
			return nil, false
		}
	}

	diskLines := splitLFLines(disk)
	seen := map[string]bool{}
	out := make([]string, 0, len(diskLines))
	topLevel := true
	for _, raw := range diskLines {
		line := trimCR(raw)
		if topLevel {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "[") {
				topLevel = false
				out = append(out, line)
				continue
			}
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				out = append(out, line)
				continue
			}
			key, ok := simpleTOMLAssignment(line)
			if !ok {
				return nil, false
			}
			if slices.Contains(codexManagedKeys, key) {
				if seen[key] {
					return nil, false
				}
				seen[key] = true
				line = managed[key]
			}
			out = append(out, line)
			continue
		}
		out = append(out, line)
	}
	for _, key := range codexManagedKeys {
		if !seen[key] {
			return nil, false
		}
	}
	return []byte(strings.Join(out, "\n")), true
}

// simpleTOMLAssignment recognizes a top-level simple assignment: an ASCII
// letters/digits/underscore/hyphen key, optional whitespace, '=', and a
// non-empty single-line value that is the only pair on the line. Quoted keys
// and multiline strings report false.
func simpleTOMLAssignment(line string) (string, bool) {
	if line == "" || line[0] == ' ' || line[0] == '\t' {
		return "", false
	}
	eq := strings.IndexByte(line, '=')
	if eq < 0 {
		return "", false
	}
	key := strings.TrimSpace(line[:eq])
	if !simpleTOMLKey(key) {
		return "", false
	}
	value := strings.TrimSpace(line[eq+1:])
	if value == "" || strings.HasPrefix(value, "=") ||
		strings.HasPrefix(value, `"""`) || strings.HasPrefix(value, `'''`) ||
		!singleTOMLValue(value) {
		return "", false
	}
	return key, true
}

// singleTOMLValue reports whether value has no bare '=' outside quoted
// strings, comments and bracketed values, so the line holds one pair.
func singleTOMLValue(value string) bool {
	var quote byte
	depth := 0
	for i := 0; i < len(value); i++ {
		c := value[i]
		if quote != 0 {
			if quote == '"' && c == '\\' {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '#':
			return true
		case '[', '{':
			depth++
		case ']', '}':
			if depth > 0 {
				depth--
			}
		case '=':
			if depth == 0 {
				return false
			}
		}
	}
	return true
}

func simpleTOMLKey(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

// readManifest loads the .bonsai/assets.json baseline, telling an installed
// project that lost its record apart from a project never initialized. A
// missing platforms list means the Claude-only era; unknown names error and
// duplicates collapse into canonical order. A missing hooks list — every
// manifest written before the SessionStart hook — means none registered.
func readManifest(dir string) (manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, ".bonsai", "assets.json"))
	if errors.Is(err, os.ErrNotExist) {
		if _, derr := os.Stat(filepath.Join(dir, ".bonsai")); derr == nil {
			return manifest{}, errors.New(".bonsai/assets.json is missing; restore it from version control (consumer projects commit it), or run bonsai init if this project was never initialized")
		}
		return manifest{}, errors.New("no .bonsai/assets.json to sync against; run bonsai init first")
	}
	if err != nil {
		return manifest{}, err
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return manifest{}, fmt.Errorf("parsing .bonsai/assets.json: %w", err)
	}
	if len(m.Platforms) == 0 {
		m.Platforms = []string{string(PlatformClaude)}
	} else {
		parsed, err := ParsePlatforms(m.Platforms)
		if err != nil {
			return manifest{}, fmt.Errorf("parsing .bonsai/assets.json platforms: %w", err)
		}
		names := make([]string, len(parsed))
		for i, p := range parsed {
			names[i] = string(p)
		}
		m.Platforms = names
	}
	return m, nil
}

// fileSHA hashes the file at path; a missing file hashes as "".
func fileSHA(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return sha256Hex(data), nil
}

// removeDirIfEmpty drops dir when it holds nothing — retired assets often
// leave an empty skill or command directory behind. Content that remains is
// not ours; the failing Remove is ignored.
func removeDirIfEmpty(dir string) {
	_ = os.Remove(dir)
}

// updateLinks rebuilds .claude/skills for the live skill set and removes
// bonsai-managed links whose skill retired. A link counts as bonsai's only
// when it points at ../../.agents/skills/<name> and <name> was in the
// baseline — the user's own links, files, and directories are left alone.
func updateLinks(dir string, src fs.FS, base []File) ([]Link, error) {
	if err := os.MkdirAll(filepath.Join(dir, ".claude", "skills"), 0o755); err != nil {
		return nil, err
	}
	retired, err := retiredSkills(base, src)
	if err != nil {
		return nil, err
	}
	skills, err := fs.ReadDir(src, ".agents/skills")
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
	entries, err := os.ReadDir(filepath.Join(dir, ".claude", "skills"))
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.Type() != fs.ModeSymlink {
			continue
		}
		target, err := os.Readlink(filepath.Join(dir, ".claude", "skills", e.Name()))
		if err != nil {
			return nil, err
		}
		if name, ok := skillLink(target); ok && retired[name] {
			if err := os.Remove(filepath.Join(dir, ".claude", "skills", e.Name())); err != nil {
				return nil, err
			}
		}
	}
	return links, nil
}

// cleanupClaudeLinks removes what init created for Claude when claude is no
// longer selected: bonsai skill symlinks under .claude/skills (whatever their
// skill's status, since the skills themselves are shared) and a CLAUDE.md
// symlink pointing at AGENTS.md. User files, directories, and other link
// targets are left in place; emptied .claude directories are removed.
func cleanupClaudeLinks(dir string) error {
	skillsDir := filepath.Join(dir, ".claude", "skills")
	entries, err := os.ReadDir(skillsDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, e := range entries {
		if e.Type() != fs.ModeSymlink {
			continue
		}
		path := filepath.Join(skillsDir, e.Name())
		target, err := os.Readlink(path)
		if err != nil {
			return err
		}
		if _, ok := skillLink(target); !ok {
			continue
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	removeDirIfEmpty(skillsDir)
	removeDirIfEmpty(filepath.Join(dir, ".claude"))

	claudeMD := filepath.Join(dir, "CLAUDE.md")
	fi, err := os.Lstat(claudeMD)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if fi.Mode()&fs.ModeSymlink == 0 {
		return nil
	}
	target, err := os.Readlink(claudeMD)
	if err != nil {
		return err
	}
	if target != "AGENTS.md" {
		return nil
	}
	return os.Remove(claudeMD)
}

// retiredSkills lists the skill directories whose files the baseline records
// but the new set no longer carries.
func retiredSkills(base []File, src fs.FS) (map[string]bool, error) {
	retired := map[string]bool{}
	for _, f := range base {
		name, ok := skillOf(f.Path)
		if !ok || retired[name] {
			continue
		}
		if _, err := fs.Stat(src, ".agents/skills/"+name); err == nil {
			continue // still shipped
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		retired[name] = true
	}
	return retired, nil
}

// skillOf maps an asset path under .agents/skills/<name>/ to <name>.
func skillOf(path string) (string, bool) {
	rest, ok := strings.CutPrefix(path, ".agents/skills/")
	if !ok {
		return "", false
	}
	name, _, hasSlash := strings.Cut(rest, "/")
	if !hasSlash {
		return "", false
	}
	return name, true
}

// skillLink recognizes a bonsai skill symlink target: ../../.agents/skills/<name>.
// Windows stores a symlink target with backslashes, so separators are
// normalized first and links written on Windows still count as bonsai's.
func skillLink(target string) (string, bool) {
	target = filepath.ToSlash(target)
	rest, ok := strings.CutPrefix(target, "../../.agents/skills/")
	if !ok || rest == "" || strings.Contains(rest, "/") {
		return "", false
	}
	return rest, true
}

// syncHarness brings the AGENTS.md harness block to harness. The baseline
// hash proves the segment unmodified; a differing segment — including under
// the empty hash of the old schema, which proves nothing — is a conflict
// unless force. A file without the marker gains the block appended, like
// init. Splicing replaces the marker line through end of file, leaving the
// bytes and the mode around it untouched.
func syncHarness(dir, baseline, harness string, force bool) (action string, conflict bool, err error) {
	path := filepath.Join(dir, "AGENTS.md")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(path, []byte(harness), 0o644); err != nil {
			return "", false, err
		}
		return "created", false, nil
	}
	if err != nil {
		return "", false, err
	}
	seg, marked := HarnessSegment(data)
	if !marked {
		if err := writeFileKeepingMode(path, []byte(appendHarness(string(data), harness))); err != nil {
			return "", false, err
		}
		return "appended", false, nil
	}
	segSHA := sha256Hex([]byte(seg))
	switch {
	case segSHA == sha256Hex([]byte(harness)):
		return "unchanged", false, nil
	case !force && segSHA != baseline:
		return "skipped", true, nil
	}
	content := strings.TrimSuffix(string(data), seg) + harness
	if err := writeFileKeepingMode(path, []byte(content)); err != nil {
		return "", false, err
	}
	return "updated", false, nil
}
