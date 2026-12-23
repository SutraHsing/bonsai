package assets

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ZCodeConfig is ZCode's workspace configuration, relative to the project
// root: where the SessionStart hook is registered.
const ZCodeConfig = ".zcode/config.json"

// ClaudeConfig is Claude Code's project configuration, relative to the project
// root: where the SessionStart hook is registered.
const ClaudeConfig = ".claude/settings.json"

// MCodeConfig is MiniMax Code's project hook configuration, relative to the
// project root: where the SessionStart hook is registered. Project files
// ignore an enabled switch — MCode turns the project's hooks on by hand in
// its settings — so registering writes none and leaves any existing one as found.
const MCodeConfig = ".minimax/hooks.json"

// HookCommand is how the CLI runs the SessionStart hook.
const HookCommand = "bonsai hook session-start"

// The notes registration leaves for the user, one line each.
const (
	// hooks.enabled was already false and is left so: the hook stays off.
	hookOffNote = "hooks.enabled is false in " + ZCodeConfig + "; the SessionStart hook stays off until you set it to true"
	// hooks.enabled was absent and got written — which switches on every hook in the file.
	hookSwitchOnNote = "hooks.enabled was absent in " + ZCodeConfig + "; set to true, which also switches on the other hooks in it"
	// disableAllHooks is already true in .claude/settings.json and is left so: every hook stays off.
	hookClaudeOffNote = "disableAllHooks is true in " + ClaudeConfig + "; the SessionStart hook stays off until you set it to false"
)

// hookEntry is the one hook entry bonsai registers, shaped as it sits in the
// decoded tree. A single Go value, so every Bonsai version declares it byte
// for byte the same: ZCode records trust by declaration content, and a
// changed entry has to be trusted again.
func hookEntry() map[string]any {
	return map[string]any{"type": "command", "command": HookCommand, "timeout": 10}
}

// HookResult reports what registering the hook did to the platform's config.
type HookResult struct {
	Added bool     // the entry was missing and is now appended
	Notes []string // what the user should know about the global switch
}

// hookSpec is one platform's layout of the SessionStart hook: where it lives,
// what the new group looks like, and which forms of the entry count as ours.
type hookSpec struct {
	platform Platform
	file     string   // config file relative to the project root
	parents  []string // object levels above SessionStart: {"hooks"} or {"hooks","events"}
	matcher  string   // the matcher of a newly added group; empty leaves it out
	process  bool     // whether the process form also counts as our entry
}

// hookSpecFor returns the spec of a platform that registers a SessionStart
// hook; ok is false for platforms without one.
func hookSpecFor(p Platform) (spec hookSpec, ok bool) {
	switch p {
	case PlatformClaude:
		return hookSpec{
			platform: PlatformClaude,
			file:     ClaudeConfig,
			parents:  []string{"hooks"},
			matcher:  "startup|resume|compact",
		}, true
	case PlatformZCode:
		return hookSpec{
			platform: PlatformZCode,
			file:     ZCodeConfig,
			parents:  []string{"hooks", "events"},
			process:  true,
		}, true
	case PlatformMCode:
		return hookSpec{
			platform: PlatformMCode,
			file:     MCodeConfig,
			parents:  []string{"hooks"},
		}, true
	}
	return hookSpec{}, false
}

// hookSpecs returns the specs of the given platforms that have one, in
// canonical platform order, without duplicates.
func hookSpecs(platforms []Platform) []hookSpec {
	var specs []hookSpec
	for _, p := range AllPlatforms {
		if !hasPlatform(platforms, p) {
			continue
		}
		if spec, ok := hookSpecFor(p); ok {
			specs = append(specs, spec)
		}
	}
	return specs
}

// RegisterHook merges the SessionStart hook into dir's config for platform p:
// appended at the end of the SessionStart array when missing — and never
// moved after that, since ZCode's trust digest covers an entry's position.
// An entry already there is left as found, whatever extra fields it carries:
// a "enabled": false on it is the user's persistent off switch, not a
// conflict to repair. ZCode's hooks.enabled turns true only where absent;
// Claude Code's disableAllHooks is never written and only reported when
// already true. MCode's project file ignores enabled, so nothing is written
// for it and no note is produced. A file needing no change is not written;
// one that is not the shape the hook needs is an error, and nothing is
// written.
func RegisterHook(dir string, p Platform) (HookResult, error) {
	spec, ok := hookSpecFor(p)
	if !ok {
		return HookResult{}, nil
	}
	c, err := readHookConfig(dir, spec)
	if err != nil {
		return HookResult{}, err
	}
	return c.register(dir)
}

// register is RegisterHook on a config already read — init and update read
// before their first write and register after their last.
func (c *hookConfig) register(dir string) (HookResult, error) {
	added, notes := c.add()
	if err := c.write(dir); err != nil {
		return HookResult{}, err
	}
	return HookResult{Added: added, Notes: notes}, nil
}

// HookRegistered reports whether dir's config for platform p already carries
// the SessionStart hook. The file is held to the same shape as RegisterHook.
func HookRegistered(dir string, p Platform) (bool, error) {
	spec, ok := hookSpecFor(p)
	if !ok {
		return false, nil
	}
	c, err := readHookConfig(dir, spec)
	if err != nil {
		return false, err
	}
	return c.hasHook(), nil
}

// UnregisterHook takes the SessionStart hook back out of dir's config for
// platform p: only bonsai's entries go, and a group left empty goes with
// them. The rest of the file keeps its shape, hooks.enabled and
// disableAllHooks included.
func UnregisterHook(dir string, p Platform) (removed bool, err error) {
	spec, ok := hookSpecFor(p)
	if !ok {
		return false, nil
	}
	c, err := readHookConfig(dir, spec)
	if err != nil {
		return false, err
	}
	return c.unregister(dir)
}

// unregister is UnregisterHook on a config already read.
func (c *hookConfig) unregister(dir string) (bool, error) {
	removed := c.remove()
	if err := c.write(dir); err != nil {
		return false, err
	}
	return removed, nil
}

// hookConfig is a platform's config as read and checked: the root object as a
// generic tree — json.Number, so numbers keep the way they were written —
// plus the bytes it came from and the layout it was read for. dirty records
// that the tree was changed.
type hookConfig struct {
	spec  hookSpec
	root  map[string]any
	data  []byte
	dirty bool
}

// readHookConfig reads dir's config for spec and checks the shape the hook
// needs: a JSON object at the root and, where present, each parent level an
// object and SessionStart an array. A missing file or one that is all
// whitespace starts from an empty object. Anything else is an error naming
// the file — init and update run this before writing a single file, so a bad
// config leaves no half-installed state behind.
func readHookConfig(dir string, spec hookSpec) (*hookConfig, error) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(spec.file)))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	c := &hookConfig{spec: spec, root: map[string]any{}, data: data}
	if len(bytes.TrimSpace(data)) == 0 {
		return c, nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", spec.file, err)
	}
	// A second Decode, not dec.More(): More only asks whether another value
	// follows, reading a stray } or ] as "nothing more" and silently dropping it.
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, fmt.Errorf("parsing %s: unexpected data after the top-level value", spec.file)
		}
		return nil, fmt.Errorf("parsing %s: %w", spec.file, err)
	}
	root, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: the top level must be a JSON object", spec.file)
	}
	obj := root
	for i, key := range spec.parents {
		path := strings.Join(spec.parents[:i+1], ".")
		if err := checkObject(obj, key, spec.file, path); err != nil {
			return nil, err
		}
		obj = object(obj, key)
	}
	sessionPath := strings.Join(append(slices.Clone(spec.parents), "SessionStart"), ".")
	if raw, there := obj["SessionStart"]; there {
		if _, isArray := raw.([]any); !isArray {
			return nil, fmt.Errorf("%s: %s must be an array", spec.file, sessionPath)
		}
	}
	c.root = root
	return c, nil
}

// object follows keys through nested objects. A key that is absent, or that
// holds no object on the way, yields nil — safe to index and to range over.
func object(obj map[string]any, keys ...string) map[string]any {
	for _, key := range keys {
		next, _ := obj[key].(map[string]any)
		obj = next
	}
	return obj
}

// checkObject requires key of obj, where present, to hold an object.
func checkObject(obj map[string]any, key, file, path string) error {
	if raw, there := obj[key]; there {
		if _, ok := raw.(map[string]any); !ok {
			return fmt.Errorf("%s: %s must be an object", file, path)
		}
	}
	return nil
}

// container returns the object holding SessionStart, nil when absent.
func (c *hookConfig) container() map[string]any {
	return object(c.root, c.spec.parents...)
}

// ensureParents creates the parent object levels that are missing and returns
// the one holding SessionStart.
func (c *hookConfig) ensureParents() map[string]any {
	obj := c.root
	for _, key := range c.spec.parents {
		next := object(obj, key)
		if next == nil {
			next = map[string]any{}
			obj[key] = next
			c.dirty = true
		}
		obj = next
	}
	return obj
}

// groups returns the SessionStart groups, each the entries of one matcher.
func (c *hookConfig) groups() []any {
	groups, _ := c.container()["SessionStart"].([]any)
	return groups
}

// group splits one decoded group into its object and its hooks list. A group
// that is no object, or whose hooks is no array, yields no list.
func group(g any) (map[string]any, []any) {
	m, _ := g.(map[string]any)
	entries, _ := m["hooks"].([]any)
	return m, entries
}

// hasHook reports whether a SessionStart group carries bonsai's entry.
func (c *hookConfig) hasHook() bool {
	for _, g := range c.groups() {
		_, entries := group(g)
		for _, e := range entries {
			if isBonsaiHook(e, c.spec.process) {
				return true
			}
		}
	}
	return false
}

// add appends the entry to the end of the SessionStart array as its own group
// unless it is there already; existing groups and entries stay as they are.
// For ZCode, hooks.enabled turns true only where absent — false is the user's
// standing decision — and the notes say what that means for the other hooks.
// For Claude Code, the root's disableAllHooks is never written and reported
// only when already true. For MCode, no global switch is written or reported:
// its project file ignores enabled and the switch is turned on in MCode's own
// settings.
func (c *hookConfig) add() (added bool, notes []string) {
	container := c.ensureParents()
	others := c.otherEntries() // counted before ours is in the tree
	if !c.hasHook() {
		g := map[string]any{}
		if c.spec.matcher != "" {
			g["matcher"] = c.spec.matcher
		}
		g["hooks"] = []any{hookEntry()}
		container["SessionStart"] = append(c.groups(), g)
		added, c.dirty = true, true
	}
	switch c.spec.platform {
	case PlatformZCode:
		hooks := object(c.root, specHookRoot)
		if enabled, ok := hooks["enabled"]; !ok {
			if others > 0 {
				notes = append(notes, hookSwitchOnNote)
			}
			hooks["enabled"] = true
			c.dirty = true
		} else if enabled == false {
			notes = append(notes, hookOffNote)
		}
	case PlatformClaude:
		if off, ok := c.root["disableAllHooks"].(bool); ok && off {
			notes = append(notes, hookClaudeOffNote)
		}
	}
	return added, notes
}

// specHookRoot is the ZCode level holding hooks.enabled — its first parent.
const specHookRoot = "hooks"

// remove takes bonsai's entries out of the SessionStart groups and drops a
// group left empty. The parent objects, the other groups, hooks.enabled and
// disableAllHooks stay.
func (c *hookConfig) remove() bool {
	container := c.container()
	if container == nil {
		return false
	}
	kept := make([]any, 0, len(c.groups()))
	removed := false
	for _, g := range c.groups() {
		m, entries := group(g)
		live := make([]any, 0, len(entries))
		mine := false
		for _, e := range entries {
			if isBonsaiHook(e, c.spec.process) {
				mine = true
				continue
			}
			live = append(live, e)
		}
		if !mine {
			kept = append(kept, g)
			continue
		}
		removed = true
		if len(live) > 0 {
			m["hooks"] = live
			kept = append(kept, g)
		}
	}
	if removed {
		container["SessionStart"] = kept
		c.dirty = true
	}
	return removed
}

// otherEntries counts the hook entries under the parent objects that are not
// bonsai's: what a written hooks.enabled switches on besides our own.
func (c *hookConfig) otherEntries() int {
	n := 0
	for v := range maps.Values(c.container()) {
		groups, _ := v.([]any)
		for _, g := range groups {
			_, entries := group(g)
			for _, e := range entries {
				if !isBonsaiHook(e, c.spec.process) {
					n++
				}
			}
		}
	}
	return n
}

// isBonsaiHook reports whether a decoded entry is the SessionStart hook: the
// command form bonsai registers, or — where the platform's spec counts it —
// the process form a hand-written entry may take. Other fields, "enabled":
// false among them, do not change whose entry it is.
func isBonsaiHook(v any, process bool) bool {
	e, ok := v.(map[string]any)
	if !ok {
		return false
	}
	command, _ := e["command"].(string)
	switch e["type"] {
	case "command":
		return command == HookCommand
	case "process":
		if !process {
			return false
		}
		args, _ := e["args"].([]any)
		return command == "bonsai" && len(args) == 2 && args[0] == "hook" && args[1] == "session-start"
	}
	return false
}

// write rewrites the file from the tree, and only when the tree changed:
// serializing sorts the keys and re-indents everything, so a file needing no
// change is not touched. Numbers keep their written form, < > & stay as they
// are, and the file ends with a newline.
func (c *hookConfig) write(dir string) error {
	if !c.dirty {
		return nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(c.root); err != nil {
		return err
	}
	if bytes.Equal(buf.Bytes(), c.data) {
		return nil
	}
	return writeFile(filepath.Join(dir, filepath.FromSlash(c.spec.file)), buf.Bytes())
}
