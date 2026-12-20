package assets

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ZCodeConfig is ZCode's workspace configuration, relative to the project
// root: where the SessionStart hook is registered.
const ZCodeConfig = ".zcode/config.json"

// HookCommand is how the CLI runs the SessionStart hook.
const HookCommand = "bonsai hook session-start"

// The notes registration leaves for the user, one line each.
const (
	// hooks.enabled was already false and is left so: the hook stays off.
	hookOffNote = "hooks.enabled is false in " + ZCodeConfig + "; the SessionStart hook stays off until you set it to true"
	// hooks.enabled was absent and got written — which switches on every hook in the file.
	hookSwitchOnNote = "hooks.enabled was absent in " + ZCodeConfig + "; set to true, which also switches on the other hooks in it"
)

// hookEntry is the one hook entry bonsai registers, shaped as it sits in the
// decoded tree. A single Go value, so every Bonsai version declares it byte
// for byte the same: ZCode records trust by declaration content, and a
// changed entry has to be trusted again.
func hookEntry() map[string]any {
	return map[string]any{"type": "command", "command": HookCommand, "timeout": 10}
}

// HookResult reports what registering the hook did to .zcode/config.json.
type HookResult struct {
	Added bool     // the entry was missing and is now appended
	Notes []string // what the user should know about hooks.enabled
}

// RegisterHook merges the SessionStart hook into dir's .zcode/config.json:
// appended at the end of hooks.events.SessionStart when missing — and never
// moved after that, since ZCode's trust digest covers an entry's position.
// An entry already there is left as found, whatever extra fields it carries:
// an "enabled": false on it is the user's persistent off switch, not a
// conflict to repair. hooks.enabled turns true only where absent. A file
// needing no change is not written; one that is not the shape the hook needs
// is an error, and nothing is written.
func RegisterHook(dir string) (HookResult, error) {
	c, err := readHookConfig(dir)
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

// HookRegistered reports whether .zcode/config.json already carries the
// SessionStart hook. The file is held to the same shape as RegisterHook.
func HookRegistered(dir string) (bool, error) {
	c, err := readHookConfig(dir)
	if err != nil {
		return false, err
	}
	return c.hasHook(), nil
}

// UnregisterHook takes the SessionStart hook back out of dir's
// .zcode/config.json: only bonsai's entries go, and a group left empty goes
// with them. The rest of the file keeps its shape, hooks.enabled included.
func UnregisterHook(dir string) (removed bool, err error) {
	c, err := readHookConfig(dir)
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

// hookConfig is .zcode/config.json as read and checked: the root object as a
// generic tree — json.Number, so numbers keep the way they were written —
// plus the bytes it came from. dirty records that the tree was changed.
type hookConfig struct {
	root  map[string]any
	data  []byte
	dirty bool
}

// readHookConfig reads dir's .zcode/config.json and checks the shape the hook
// needs: a JSON object at the root and, where present, hooks an object,
// hooks.events an object, hooks.events.SessionStart an array. A missing file
// or one that is all whitespace starts from an empty object. Anything else is
// an error naming the file — init and update run this before writing a single
// file, so a bad config leaves no half-installed state behind.
func readHookConfig(dir string) (*hookConfig, error) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(ZCodeConfig)))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	c := &hookConfig{root: map[string]any{}, data: data}
	if len(bytes.TrimSpace(data)) == 0 {
		return c, nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", ZCodeConfig, err)
	}
	// A second Decode, not dec.More(): More only asks whether another value
	// follows, reading a stray } or ] as "nothing more" and silently dropping it.
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("parsing %s: unexpected data after the top-level value", ZCodeConfig)
		}
		return nil, fmt.Errorf("parsing %s: %w", ZCodeConfig, err)
	}
	root, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: the top level must be a JSON object", ZCodeConfig)
	}
	if err := checkObject(root, "hooks", "hooks"); err != nil {
		return nil, err
	}
	events := object(root, "hooks")
	if err := checkObject(events, "events", "hooks.events"); err != nil {
		return nil, err
	}
	if raw, there := object(events, "events")["SessionStart"]; there {
		if _, isArray := raw.([]any); !isArray {
			return nil, fmt.Errorf("%s: hooks.events.SessionStart must be an array", ZCodeConfig)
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
func checkObject(obj map[string]any, key, path string) error {
	if raw, there := obj[key]; there {
		if _, ok := raw.(map[string]any); !ok {
			return fmt.Errorf("%s: %s must be an object", ZCodeConfig, path)
		}
	}
	return nil
}

// groups returns the SessionStart groups, each the entries of one matcher.
func (c *hookConfig) groups() []any {
	groups, _ := object(c.root, "hooks", "events")["SessionStart"].([]any)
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
			if isBonsaiHook(e) {
				return true
			}
		}
	}
	return false
}

// add appends the entry to the end of hooks.events.SessionStart as its own
// group unless it is there already; existing groups and entries stay as they
// are. hooks.enabled turns true only where absent — false is the user's
// standing decision. The notes say what that means for the other hooks.
func (c *hookConfig) add() (added bool, notes []string) {
	hooks := object(c.root, "hooks")
	if hooks == nil {
		hooks = map[string]any{}
		c.root["hooks"] = hooks
	}
	events := object(hooks, "events")
	if events == nil {
		events = map[string]any{}
		hooks["events"] = events
	}
	others := c.otherEntries() // counted before ours is in the tree
	if !c.hasHook() {
		events["SessionStart"] = append(c.groups(), map[string]any{"hooks": []any{hookEntry()}})
		added, c.dirty = true, true
	}
	if enabled, ok := hooks["enabled"]; !ok {
		if others > 0 {
			notes = append(notes, hookSwitchOnNote)
		}
		hooks["enabled"] = true
		c.dirty = true
	} else if enabled == false {
		notes = append(notes, hookOffNote)
	}
	return added, notes
}

// remove takes bonsai's entries out of the SessionStart groups and drops a
// group left empty. The events, the other groups, and hooks.enabled stay.
func (c *hookConfig) remove() bool {
	events := object(c.root, "hooks", "events")
	kept := make([]any, 0, len(c.groups()))
	removed := false
	for _, g := range c.groups() {
		m, entries := group(g)
		live := make([]any, 0, len(entries))
		mine := false
		for _, e := range entries {
			if isBonsaiHook(e) {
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
		events["SessionStart"] = kept
		c.dirty = true
	}
	return removed
}

// otherEntries counts the hook entries under hooks.events that are not
// bonsai's: what a written hooks.enabled switches on besides our own.
func (c *hookConfig) otherEntries() int {
	n := 0
	for _, v := range object(c.root, "hooks", "events") {
		groups, _ := v.([]any)
		for _, g := range groups {
			_, entries := group(g)
			for _, e := range entries {
				if !isBonsaiHook(e) {
					n++
				}
			}
		}
	}
	return n
}

// isBonsaiHook reports whether a decoded entry is the SessionStart hook: the
// command form bonsai registers, or the process form a hand-written entry may
// take. Other fields — "enabled": false among them — do not change whose
// entry it is.
func isBonsaiHook(v any) bool {
	e, ok := v.(map[string]any)
	if !ok {
		return false
	}
	command, _ := e["command"].(string)
	switch e["type"] {
	case "command":
		return command == HookCommand
	case "process":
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
	return writeFile(filepath.Join(dir, filepath.FromSlash(ZCodeConfig)), buf.Bytes())
}
