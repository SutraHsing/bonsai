package assets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// wantHookFile is .zcode/config.json as registration writes it over a file
// that is missing or blank: keys sorted, two-space indented, our entry last.
const wantHookFile = `{
  "hooks": {
    "enabled": true,
    "events": {
      "SessionStart": [
        {
          "hooks": [
            {
              "command": "bonsai hook session-start",
              "timeout": 10,
              "type": "command"
            }
          ]
        }
      ]
    }
  }
}
`

// decodeJSON parses JSON the way registration does — numbers kept as written
// — so two documents compare equal by value whatever their layout.
func decodeJSON(t *testing.T, data string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decoding %q: %v", data, err)
	}
	return v
}

// decodeHookConfig is decodeJSON for a whole .zcode/config.json.
func decodeHookConfig(t *testing.T, data string) map[string]any {
	t.Helper()
	return decodeJSON(t, data).(map[string]any)
}

// sessionStartOf returns the decoded SessionStart groups of a config.
func sessionStartOf(root map[string]any) []any {
	events := object(root, "hooks", "events")
	groups, _ := events["SessionStart"].([]any)
	return groups
}

func hookConfigPath(dir string) string {
	return filepath.Join(dir, filepath.FromSlash(ZCodeConfig))
}

func TestHookRegisterCreatesFile(t *testing.T) {
	dir := t.TempDir()
	res, err := RegisterHook(dir, PlatformZCode)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if !res.Added || res.Notes != nil {
		t.Errorf("first pass = %+v, want Added and no notes", res)
	}
	if got := readDisk(t, dir, ZCodeConfig); got != wantHookFile {
		t.Errorf(".zcode/config.json =\n%s\nwant\n%s", got, wantHookFile)
	}
	if ok, err := HookRegistered(dir, PlatformZCode); err != nil || !ok {
		t.Errorf("HookRegistered = %v, %v; want true", ok, err)
	}

	// A second pass finds the entry and writes nothing — the file is read-only
	// to prove it.
	if err := os.Chmod(hookConfigPath(dir), 0o444); err != nil {
		t.Fatal(err)
	}
	res, err = RegisterHook(dir, PlatformZCode)
	if err != nil {
		t.Fatalf("second RegisterHook: %v", err)
	}
	if res.Added || res.Notes != nil {
		t.Errorf("second pass = %+v, want nothing added and no notes", res)
	}
	if got := readDisk(t, dir, ZCodeConfig); got != wantHookFile {
		t.Errorf("second pass changed .zcode/config.json:\n%s", got)
	}
}

func TestHookRegisterBlankFile(t *testing.T) {
	for _, blank := range []struct{ name, content string }{
		{"empty", ""},
		{"whitespace", " \n\t\r\n"},
	} {
		t.Run(blank.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDisk(t, dir, ZCodeConfig, blank.content)
			res, err := RegisterHook(dir, PlatformZCode)
			if err != nil || !res.Added || res.Notes != nil {
				t.Fatalf("RegisterHook = %+v, %v; want Added and no notes", res, err)
			}
			if got := readDisk(t, dir, ZCodeConfig); got != wantHookFile {
				t.Errorf(".zcode/config.json =\n%s\nwant\n%s", got, wantHookFile)
			}
		})
	}
}

// TestHookRegisterPreservesOtherKeys covers the rest of the file: every other
// value comes back equal, numbers and strings keep the way they were written,
// and the other events are left alone — the keys are resorted, nothing else.
func TestHookRegisterPreservesOtherKeys(t *testing.T) {
	dir := t.TempDir()
	const before = `{"model":"gpt&<p>","limits":{"a":1.0,"b":1e3,"c":123456789012345678901234567890,"d":-0.5,"e":9007199254740993},"ui":{"title":"<y & z>"},"z":1,"hooks":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}]}}}`
	writeDisk(t, dir, ZCodeConfig, before)

	res, err := RegisterHook(dir, PlatformZCode)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if !res.Added || !reflect.DeepEqual(res.Notes, []string{hookSwitchOnNote}) {
		t.Errorf("RegisterHook = %+v, want Added and the switching-on note", res)
	}

	after := readDisk(t, dir, ZCodeConfig)
	got, want := decodeHookConfig(t, after), decodeHookConfig(t, before)
	for key, v := range want {
		if key != "hooks" && !reflect.DeepEqual(got[key], v) {
			t.Errorf("%s = %v, want %v", key, got[key], v)
		}
	}
	if !reflect.DeepEqual(object(got, "hooks", "events")["Stop"], object(want, "hooks", "events")["Stop"]) {
		t.Errorf("the Stop event changed:\n%s", after)
	}
	if object(got, "hooks")["enabled"] != true {
		t.Errorf("hooks.enabled = %v, want true", object(got, "hooks")["enabled"])
	}
	for _, literal := range []string{
		`"a": 1.0`, `"b": 1e3`, `"c": 123456789012345678901234567890`, `"e": 9007199254740993`,
		`"model": "gpt&<p>"`, `"title": "<y & z>"`, `"command": "echo stop"`,
	} {
		if !strings.Contains(after, literal) {
			t.Errorf(".zcode/config.json lost %q:\n%s", literal, after)
		}
	}
	for _, escaped := range []string{`\u003c`, `\u003e`, `\u0026`, `1e+03`} {
		if strings.Contains(after, escaped) {
			t.Errorf(".zcode/config.json holds %q, want the original spelling:\n%s", escaped, after)
		}
	}
}

// TestHookRegisterExistingEntryUntouched covers the entry already there: it
// is recognized by its command, left exactly as found, and the file is not
// rewritten — it is compact and read-only, so a rewrite would show.
func TestHookRegisterExistingEntryUntouched(t *testing.T) {
	dir := t.TempDir()
	const before = `{"hooks":{"enabled":true,"events":{"SessionStart":[{"hooks":[{"timeout":10,"command":"bonsai hook session-start","type":"command","statusMessage":"bonsai"}]}]}},"x":1}`
	writeDisk(t, dir, ZCodeConfig, before)
	if err := os.Chmod(hookConfigPath(dir), 0o444); err != nil {
		t.Fatal(err)
	}

	if ok, err := HookRegistered(dir, PlatformZCode); err != nil || !ok {
		t.Fatalf("HookRegistered = %v, %v; want true", ok, err)
	}
	res, err := RegisterHook(dir, PlatformZCode)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if res.Added || res.Notes != nil {
		t.Errorf("RegisterHook = %+v, want nothing added and no notes", res)
	}
	if got := readDisk(t, dir, ZCodeConfig); got != before {
		t.Errorf("a file needing no change was rewritten:\n%s", got)
	}
}

// TestHookRegisterAppendsAtEnd pins where a new entry goes — after every
// group already there, as its own group — and that they come through intact.
func TestHookRegisterAppendsAtEnd(t *testing.T) {
	dir := t.TempDir()
	const before = `{"hooks":{"enabled":true,"events":{"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]},{"hooks":[{"type":"command","command":"echo yours"},{"type":"prompt","prompt":"hi"}]}]}}}`
	writeDisk(t, dir, ZCodeConfig, before)

	res, err := RegisterHook(dir, PlatformZCode)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if !res.Added || res.Notes != nil {
		t.Errorf("RegisterHook = %+v, want Added and no notes", res)
	}
	groups, want := sessionStartOf(decodeHookConfig(t, readDisk(t, dir, ZCodeConfig))), sessionStartOf(decodeHookConfig(t, before))
	if len(groups) != len(want)+1 {
		t.Fatalf("%d SessionStart groups, want %d", len(groups), len(want)+1)
	}
	for i := range want {
		if !reflect.DeepEqual(groups[i], want[i]) {
			t.Errorf("group %d = %v, want %v", i, groups[i], want[i])
		}
	}
	if added := groups[len(want)]; !reflect.DeepEqual(added, decodeHookConfig(t, `{"hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]}`)) {
		t.Errorf("the appended group = %v", added)
	}
}

func TestHookRegisterEnabledNotes(t *testing.T) {
	t.Run("false stays false, with the note", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":false,"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}}`)
		res, err := RegisterHook(dir, PlatformZCode)
		if err != nil || !res.Added || !reflect.DeepEqual(res.Notes, []string{hookOffNote}) {
			t.Fatalf("RegisterHook = %+v, %v; want Added and the off note", res, err)
		}
		after := readDisk(t, dir, ZCodeConfig)
		if !strings.Contains(after, `"enabled": false`) || strings.Contains(after, `"enabled": true`) {
			t.Errorf("hooks.enabled was turned on:\n%s", after)
		}
	})

	t.Run("absent with other hooks: written, with the note", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}],"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}}`)
		res, err := RegisterHook(dir, PlatformZCode)
		if err != nil || !res.Added || !reflect.DeepEqual(res.Notes, []string{hookSwitchOnNote}) {
			t.Fatalf("RegisterHook = %+v, %v; want Added and the switching-on note", res, err)
		}
		if after := readDisk(t, dir, ZCodeConfig); !strings.Contains(after, `"enabled": true`) {
			t.Errorf("hooks.enabled was not written:\n%s", after)
		}
	})

	t.Run("absent with no other hook: written, no note", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"events":{}},"x":1}`)
		res, err := RegisterHook(dir, PlatformZCode)
		if err != nil || !res.Added || res.Notes != nil {
			t.Errorf("RegisterHook = %+v, %v; want Added and no notes", res, err)
		}
		if after := readDisk(t, dir, ZCodeConfig); !strings.Contains(after, `"enabled": true`) {
			t.Errorf("hooks.enabled was not written:\n%s", after)
		}
	})

	t.Run("absent with only ours already there: written, no note", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"events":{"SessionStart":[{"hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]}]}}}`)
		res, err := RegisterHook(dir, PlatformZCode)
		if err != nil || res.Added || res.Notes != nil {
			t.Errorf("RegisterHook = %+v, %v; want nothing added and no notes", res, err)
		}
		after := readDisk(t, dir, ZCodeConfig)
		if !strings.Contains(after, `"enabled": true`) || len(sessionStartOf(decodeHookConfig(t, after))) != 1 {
			t.Errorf(".zcode/config.json =\n%s\nwant enabled true and the one group", after)
		}
	})

	t.Run("already true: no note", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":true,"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}}`)
		if res, err := RegisterHook(dir, PlatformZCode); err != nil || res.Notes != nil {
			t.Errorf("RegisterHook = %+v, %v; want no notes", res, err)
		}
	})
}

// TestHookRegisterDisabledEntryIsOurs covers the persistent off switch: an
// entry carrying "enabled": false is still bonsai's — recognized, never
// duplicated, and left off through a rewrite triggered by something else.
func TestHookRegisterDisabledEntryIsOurs(t *testing.T) {
	dir := t.TempDir()
	const entry = `{"type":"command","command":"bonsai hook session-start","timeout":10,"enabled":false}`
	writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":true,"events":{"SessionStart":[{"hooks":[`+entry+`]}]}}}`)
	if ok, err := HookRegistered(dir, PlatformZCode); err != nil || !ok {
		t.Fatalf("HookRegistered = %v, %v; want true", ok, err)
	}
	res, err := RegisterHook(dir, PlatformZCode)
	if err != nil || res.Added || res.Notes != nil {
		t.Errorf("RegisterHook = %+v, %v; want nothing added and no notes", res, err)
	}

	// hooks.enabled absent: the pass rewrites the file, and the switch must
	// come through it.
	writeDisk(t, dir, ZCodeConfig, `{"hooks":{"events":{"SessionStart":[{"hooks":[`+entry+`]}]}},"x":1}`)
	res, err = RegisterHook(dir, PlatformZCode)
	if err != nil || res.Added || res.Notes != nil {
		t.Fatalf("RegisterHook = %+v, %v; want nothing added and no notes", res, err)
	}
	after := readDisk(t, dir, ZCodeConfig)
	groups := sessionStartOf(decodeHookConfig(t, after))
	entries, _ := groups[0].(map[string]any)["hooks"].([]any)
	if len(groups) != 1 || !reflect.DeepEqual(entries[0], decodeHookConfig(t, entry)) {
		t.Errorf("the switched-off entry was changed:\n%s", after)
	}
}

func TestHookProcessEntryIsOurs(t *testing.T) {
	const process = `{"type":"process","command":"bonsai","args":["hook","session-start"]}`
	t.Run("the process form is recognized and left alone", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":true,"events":{"SessionStart":[{"hooks":[`+process+`]},{"hooks":[{"type":"process","command":"bonsai","args":["hook","other"]}]}]}}}`)
		if err := os.Chmod(hookConfigPath(dir), 0o444); err != nil {
			t.Fatal(err)
		}
		if ok, err := HookRegistered(dir, PlatformZCode); err != nil || !ok {
			t.Fatalf("HookRegistered = %v, %v; want true", ok, err)
		}
		if res, err := RegisterHook(dir, PlatformZCode); err != nil || res.Added {
			t.Errorf("RegisterHook = %+v, %v; want nothing added", res, err)
		}
	})

	// Near misses are someone else's: each leaves the hook unregistered, so
	// a pass appends the real entry beside it.
	for _, other := range []string{
		`{"type":"process","command":"other","args":["hook","session-start"]}`,
		`{"type":"process","command":"bonsai","args":["hook"]}`,
		`{"type":"process","command":"bonsai","args":["hook","session-start","x"]}`,
		`{"type":"prompt","prompt":"bonsai hook session-start"}`,
		`{"type":"command","command":"bonsai hook session-start --session x"}`,
		`{"type":"command","command":"echo bonsai hook session-start"}`,
	} {
		t.Run(other, func(t *testing.T) {
			dir := t.TempDir()
			writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":true,"events":{"SessionStart":[{"hooks":[`+other+`]}]}}}`)
			if ok, err := HookRegistered(dir, PlatformZCode); err != nil || ok {
				t.Fatalf("HookRegistered = %v, %v; want false", ok, err)
			}
			res, err := RegisterHook(dir, PlatformZCode)
			if err != nil || !res.Added {
				t.Fatalf("RegisterHook = %+v, %v; want Added", res, err)
			}
			if groups := sessionStartOf(decodeHookConfig(t, readDisk(t, dir, ZCodeConfig))); len(groups) != 2 {
				t.Errorf("%d SessionStart groups, want the other entry's and ours", len(groups))
			}
		})
	}
}

func TestHookUnregister(t *testing.T) {
	dir := t.TempDir()
	const before = `{"hooks":{"enabled":false,"events":{"SessionStart":[{"matcher":"a","hooks":[{"type":"command","command":"echo mine"}]},{"matcher":"b","hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]},{"matcher":"c","hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10},{"type":"command","command":"echo yours"}]}],"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}]}},"mcp":{"servers":{"x":1.0}}}`
	writeDisk(t, dir, ZCodeConfig, before)

	removed, err := UnregisterHook(dir, PlatformZCode)
	if err != nil || !removed {
		t.Fatalf("UnregisterHook = %v, %v; want removed", removed, err)
	}
	after := readDisk(t, dir, ZCodeConfig)
	got, want := decodeHookConfig(t, after), decodeHookConfig(t, before)
	wantGroups := decodeJSON(t, `[{"matcher":"a","hooks":[{"type":"command","command":"echo mine"}]},{"matcher":"c","hooks":[{"type":"command","command":"echo yours"}]}]`)
	if have := got["hooks"].(map[string]any)["events"].(map[string]any)["SessionStart"]; !reflect.DeepEqual(have, wantGroups) {
		t.Errorf("SessionStart groups = %v, want %v", have, wantGroups)
	}
	for _, key := range []string{"mcp"} {
		if !reflect.DeepEqual(got[key], want[key]) {
			t.Errorf("%s = %v, want %v", key, got[key], want[key])
		}
	}
	if !reflect.DeepEqual(object(got, "hooks", "events")["Stop"], object(want, "hooks", "events")["Stop"]) {
		t.Errorf("the Stop event changed:\n%s", after)
	}
	if object(got, "hooks")["enabled"] != false {
		t.Errorf("hooks.enabled = %v, want false kept", object(got, "hooks")["enabled"])
	}
	if !strings.Contains(after, `"x": 1.0`) {
		t.Errorf("the number lost its spelling:\n%s", after)
	}
	if ok, err := HookRegistered(dir, PlatformZCode); err != nil || ok {
		t.Errorf("HookRegistered = %v, %v; want false", ok, err)
	}

	// Nothing of ours is left: a second pass removes nothing and writes nothing.
	if err := os.Chmod(hookConfigPath(dir), 0o444); err != nil {
		t.Fatal(err)
	}
	if removed, err := UnregisterHook(dir, PlatformZCode); err != nil || removed {
		t.Errorf("second UnregisterHook = %v, %v; want nothing removed", removed, err)
	}
	if got := readDisk(t, dir, ZCodeConfig); got != after {
		t.Errorf("a file needing no change was rewritten:\n%s", got)
	}
}

// TestHookUnregisterOwnFile covers taking the entry out of a file registration
// itself created: the group goes with it, the array and hooks.enabled stay —
// only what is ours is touched.
func TestHookUnregisterOwnFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := RegisterHook(dir, PlatformZCode); err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	removed, err := UnregisterHook(dir, PlatformZCode)
	if err != nil || !removed {
		t.Fatalf("UnregisterHook = %v, %v; want removed", removed, err)
	}
	root := decodeHookConfig(t, readDisk(t, dir, ZCodeConfig))
	if groups := sessionStartOf(root); len(groups) != 0 {
		t.Errorf("SessionStart groups = %v, want none", groups)
	}
	if object(root, "hooks")["enabled"] != true {
		t.Errorf("hooks.enabled = %v, want true left as found", object(root, "hooks")["enabled"])
	}

	t.Run("missing file", func(t *testing.T) {
		dir := t.TempDir()
		if removed, err := UnregisterHook(dir, PlatformZCode); err != nil || removed {
			t.Errorf("UnregisterHook = %v, %v; want nothing removed", removed, err)
		}
		if _, err := os.Stat(hookConfigPath(dir)); !os.IsNotExist(err) {
			t.Errorf("UnregisterHook created .zcode/config.json, stat err = %v", err)
		}
	})
}

// TestHookConfigInvalid covers what is refused: the file is not one JSON
// document of the shape the hook needs. Every entry point errors, naming the
// file, and the file stays as it was.
func TestHookConfigInvalid(t *testing.T) {
	for _, tt := range []struct{ name, content, wantErr string }{
		{"not json", "not json", "parsing .zcode/config.json"},
		{"truncated", `{"hooks":{`, "parsing .zcode/config.json"},
		{"two documents", `{} {}`, "parsing .zcode/config.json"},
		{"trailing junk", "{}\njunk", "parsing .zcode/config.json"},
		{"trailing closing brace", `{"hooks":{}}}`, "parsing .zcode/config.json"},
		{"trailing closing bracket", `{}]`, "parsing .zcode/config.json"},
		{"root is an array", `[{"hooks":{}}]`, "the top level must be a JSON object"},
		{"root is a string", `"hooks"`, "the top level must be a JSON object"},
		{"hooks is an array", `{"hooks":[]}`, "hooks must be an object"},
		{"hooks is null", `{"hooks":null}`, "hooks must be an object"},
		{"events is an array", `{"hooks":{"events":[]}}`, "hooks.events must be an object"},
		{"events is null", `{"hooks":{"events":null}}`, "hooks.events must be an object"},
		{"SessionStart is an object", `{"hooks":{"events":{"SessionStart":{}}}}`, "hooks.events.SessionStart must be an array"},
		{"SessionStart is null", `{"hooks":{"events":{"SessionStart":null}}}`, "hooks.events.SessionStart must be an array"},
		{"SessionStart is a string", `{"hooks":{"events":{"SessionStart":"x"}}}`, "hooks.events.SessionStart must be an array"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDisk(t, dir, ZCodeConfig, tt.content)
			before := readDisk(t, dir, ZCodeConfig)

			if _, err := RegisterHook(dir, PlatformZCode); err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("RegisterHook = %v, want an error containing %q", err, tt.wantErr)
			}
			if _, err := HookRegistered(dir, PlatformZCode); err == nil || !strings.Contains(err.Error(), ZCodeConfig) {
				t.Errorf("HookRegistered = %v, want an error naming the file", err)
			}
			if _, err := UnregisterHook(dir, PlatformZCode); err == nil || !strings.Contains(err.Error(), ZCodeConfig) {
				t.Errorf("UnregisterHook = %v, want an error naming the file", err)
			}
			if after := readDisk(t, dir, ZCodeConfig); after != before {
				t.Errorf("an invalid .zcode/config.json was rewritten:\n%s", after)
			}
		})
	}
}

// TestHookManifestListsPlatform pins the manifest side of the record: the
// platform whose hook is registered is listed under hooks, and no hook means
// no key.
func TestHookManifestListsPlatform(t *testing.T) {
	m := manifest{Version: "v", Files: []File{}}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"hooks"`) {
		t.Errorf("manifest without hooks carries the key: %s", data)
	}
	data, err = json.Marshal(manifest{Hooks: platformNames([]Platform{PlatformZCode})})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"hooks":["zcode"]`) {
		t.Errorf("manifest hooks = %s, want [\"zcode\"]", data)
	}
}

// --- init and update ---

// TestInitRegistersHook covers init's side: zcode selected registers the hook
// and records it; a config that is already there keeps the rest of itself;
// without zcode the config is not so much as read.
func TestInitRegistersHook(t *testing.T) {
	t.Run("fresh project", func(t *testing.T) {
		dir := t.TempDir()
		res, err := Init(dir, "vtest", []Platform{PlatformCodex, PlatformZCode})
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		if got := readDisk(t, dir, ZCodeConfig); got != wantHookFile {
			t.Errorf(".zcode/config.json =\n%s\nwant\n%s", got, wantHookFile)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"zcode"}) {
			t.Errorf("manifest hooks = %v, want [zcode]", m.Hooks)
		}
		if !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformZCode}) || res.HookNotes != nil {
			t.Errorf("HooksAdded = %v, HookNotes = %v; want [zcode] and none", res.HooksAdded, res.HookNotes)
		}
	})

	t.Run("a config already there", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":false,"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]}]}},"model":"m"}`)
		res, err := Init(dir, "vtest", []Platform{PlatformZCode})
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		if !reflect.DeepEqual(res.HookNotes, []string{hookOffNote}) {
			t.Errorf("HookNotes = %v, want the off note", res.HookNotes)
		}
		root := decodeHookConfig(t, readDisk(t, dir, ZCodeConfig))
		if object(root, "hooks")["enabled"] != false || root["model"] != "m" || len(sessionStartOf(root)) != 2 {
			t.Errorf(".zcode/config.json =\n%s\nwant both entries, enabled false, the model", readDisk(t, dir, ZCodeConfig))
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"zcode"}) {
			t.Errorf("manifest hooks = %v, want [zcode]", m.Hooks)
		}
	})

	t.Run("claude selected: settings.json registered, zcode untouched", func(t *testing.T) {
		dir := t.TempDir()
		res, err := Init(dir, "vtest", []Platform{PlatformClaude})
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		if got := readDisk(t, dir, ClaudeConfig); got != wantClaudeFile {
			t.Errorf(".claude/settings.json =\n%s\nwant\n%s", got, wantClaudeFile)
		}
		if _, err := os.Stat(hookConfigPath(dir)); !os.IsNotExist(err) {
			t.Errorf("init with claude created .zcode/config.json, stat err = %v", err)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude"}) {
			t.Errorf("manifest hooks = %v, want [claude]", m.Hooks)
		}
		if !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformClaude}) || res.HookNotes != nil {
			t.Errorf("HooksAdded = %v, HookNotes = %v; want [claude] and none", res.HooksAdded, res.HookNotes)
		}
	})

	t.Run("without a hook platform the configs are neither read nor written", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ZCodeConfig, "not json")
		writeDisk(t, dir, ClaudeConfig, "not json")
		res, err := Init(dir, "vtest", []Platform{PlatformCodex})
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		if res.HooksAdded != nil || res.HookNotes != nil {
			t.Errorf("HooksAdded = %v, HookNotes = %v; want none", res.HooksAdded, res.HookNotes)
		}
		if got := readDisk(t, dir, ZCodeConfig); got != "not json" {
			t.Errorf(".zcode/config.json = %q, want it untouched", got)
		}
		if got := readDisk(t, dir, ClaudeConfig); got != "not json" {
			t.Errorf(".claude/settings.json = %q, want it untouched", got)
		}
		if data, err := os.ReadFile(filepath.Join(dir, ".bonsai", "assets.json")); err != nil || strings.Contains(string(data), `"hooks"`) {
			t.Errorf("manifest records hooks without a hook platform: %s (%v)", data, err)
		}
	})

	t.Run("claude and zcode together, notes in platform order", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ClaudeConfig, `{"disableAllHooks":true,"theme":"dark","hooks":{"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]}]}}`)
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":false,"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}}`)
		res, err := Init(dir, "vtest", []Platform{PlatformClaude, PlatformZCode})
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude", "zcode"}) {
			t.Errorf("manifest hooks = %v, want [claude zcode]", m.Hooks)
		}
		if !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformClaude, PlatformZCode}) {
			t.Errorf("HooksAdded = %v, want [claude zcode]", res.HooksAdded)
		}
		if !reflect.DeepEqual(res.HookNotes, []string{hookClaudeOffNote, hookOffNote}) {
			t.Errorf("HookNotes = %v, want claude's note before zcode's", res.HookNotes)
		}
		claudeRoot := decodeHookConfig(t, readDisk(t, dir, ClaudeConfig))
		if claudeRoot["theme"] != "dark" || claudeRoot["disableAllHooks"] != true || len(sessionStartOfClaude(claudeRoot)) != 2 {
			t.Errorf(".claude/settings.json =\n%s\nwant theme, disableAllHooks true, and both groups", readDisk(t, dir, ClaudeConfig))
		}
		zcodeRoot := decodeHookConfig(t, readDisk(t, dir, ZCodeConfig))
		if object(zcodeRoot, "hooks")["enabled"] != false || len(sessionStartOf(zcodeRoot)) != 2 {
			t.Errorf(".zcode/config.json =\n%s\nwant enabled false and both groups", readDisk(t, dir, ZCodeConfig))
		}
	})

	t.Run("codex creates no hook config", func(t *testing.T) {
		dir := t.TempDir()
		res, err := Init(dir, "vtest", []Platform{PlatformCodex})
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		for _, rel := range []string{ClaudeConfig, ZCodeConfig} {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); !os.IsNotExist(err) {
				t.Errorf("%s should not exist, stat err = %v", rel, err)
			}
		}
		if res.HooksAdded != nil || res.HookNotes != nil {
			t.Errorf("HooksAdded = %v, HookNotes = %v; want none", res.HooksAdded, res.HookNotes)
		}
	})
}

// TestInitInvalidHookConfigWritesNothing covers the order: the hook config is
// checked before the first write, so a bad one leaves the directory as it was.
func TestInitInvalidHookConfigWritesNothing(t *testing.T) {
	dir := t.TempDir()
	writeDisk(t, dir, ZCodeConfig, "not json")

	_, err := Init(dir, "vtest", []Platform{PlatformZCode})
	if err == nil || !strings.Contains(err.Error(), ZCodeConfig) {
		t.Fatalf("Init = %v, want an error naming .zcode/config.json", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != ".zcode" {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		t.Errorf("a refused init left %v behind, want only .zcode", names)
	}
	if sub, err := os.ReadDir(filepath.Join(dir, ".zcode")); err != nil || len(sub) != 1 || sub[0].Name() != "config.json" {
		t.Errorf(".zcode holds more than the config: %v (%v)", sub, err)
	}
}

// installedZCode is a project init'ed for zcode (and claude when withClaude),
// with the asset set Update needs.
func installedZCode(t *testing.T, withClaude bool) (dir string, files []File) {
	t.Helper()
	dir = t.TempDir()
	platforms := []Platform{PlatformZCode}
	if withClaude {
		platforms = []Platform{PlatformClaude, PlatformZCode}
	}
	if _, err := Init(dir, "v1", platforms); err != nil {
		t.Fatalf("Init: %v", err)
	}
	files, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	return dir, files
}

func runUpdate(t *testing.T, dir string, files []File, force bool, platforms ...Platform) (Result, error) {
	t.Helper()
	return Update(dir, "v2", FS(), files, HarnessBlock(), force, platforms)
}

// TestUpdateHookAdopted covers the entry already there: a pass over an
// install changes nothing in the config and records nothing new — including
// the manifest written before the hook existed, which lacked the record.
func TestUpdateHookAdopted(t *testing.T) {
	dir, files := installedZCode(t, false)

	// The manifest of a binary without the hook: the same install, no record.
	writePlatformBaseline(t, dir, sha256Hex([]byte(HarnessBlock())), []string{"zcode"}, files)
	before := readDisk(t, dir, ZCodeConfig)

	res, err := runUpdate(t, dir, files, false)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if res.HooksAdded != nil || res.HookNotes != nil || res.Conflicts != nil {
		t.Errorf("Update = %+v, want no hook change, note, or conflict", res)
	}
	if got := readDisk(t, dir, ZCodeConfig); got != before {
		t.Errorf(".zcode/config.json changed:\n%s", got)
	}
	if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"zcode"}) {
		t.Errorf("manifest hooks = %v, want [zcode] adopted from the config", m.Hooks)
	}
}

// TestUpdateHookRemovedConflict covers the entry deleted by hand: without
// --force it is reported as a conflict and stays out, the record staying too
// so the next run reports it again; --force puts it back.
func TestUpdateHookRemovedConflict(t *testing.T) {
	dir, files := installedZCode(t, false)
	const removed = `{"hooks":{"enabled":true,"events":{"SessionStart":[]}}}`
	writeDisk(t, dir, ZCodeConfig, removed)

	for _, attempt := range []string{"first", "rerun"} {
		res, err := runUpdate(t, dir, files, false)
		if err != nil {
			t.Fatalf("%s Update: %v", attempt, err)
		}
		if !reflect.DeepEqual(res.Conflicts, []string{ZCodeConfig}) {
			t.Errorf("%s Conflicts = %v, want [%s]", attempt, res.Conflicts, ZCodeConfig)
		}
		if res.HooksAdded != nil {
			t.Errorf("%s HooksAdded = %v, want none", attempt, res.HooksAdded)
		}
		if got := readDisk(t, dir, ZCodeConfig); got != removed {
			t.Errorf("%s: the deleted entry was put back without --force:\n%s", attempt, got)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"zcode"}) {
			t.Errorf("%s: manifest hooks = %v, want [zcode] kept", attempt, m.Hooks)
		}
	}

	res, err := runUpdate(t, dir, files, true)
	if err != nil {
		t.Fatalf("Update --force: %v", err)
	}
	if res.Conflicts != nil || !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformZCode}) {
		t.Errorf("forced Update = %+v, want no conflict and the hook added", res)
	}
	if got := readDisk(t, dir, ZCodeConfig); got != wantHookFile {
		t.Errorf(".zcode/config.json after --force =\n%s\nwant\n%s", got, wantHookFile)
	}
	if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"zcode"}) {
		t.Errorf("manifest hooks = %v, want [zcode]", m.Hooks)
	}
}

// TestUpdateHookAdded covers the upgrade path: an install from before the
// hook (no record, no entry) gains the entry — reported, since it has to be
// trusted — and the notes come with it.
func TestUpdateHookAdded(t *testing.T) {
	dir, files := installedZCode(t, false)
	writePlatformBaseline(t, dir, sha256Hex([]byte(HarnessBlock())), []string{"zcode"}, files)
	writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":false,"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}}`)

	res, err := runUpdate(t, dir, files, false)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if res.Conflicts != nil || !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformZCode}) {
		t.Errorf("Update = %+v, want the hook added and no conflict", res)
	}
	if !reflect.DeepEqual(res.HookNotes, []string{hookOffNote}) {
		t.Errorf("HookNotes = %v, want the off note", res.HookNotes)
	}
	root := decodeHookConfig(t, readDisk(t, dir, ZCodeConfig))
	if object(root, "hooks")["enabled"] != false || len(sessionStartOf(root)) != 2 {
		t.Errorf(".zcode/config.json =\n%s\nwant both entries and enabled false", readDisk(t, dir, ZCodeConfig))
	}
	if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"zcode"}) {
		t.Errorf("manifest hooks = %v, want [zcode]", m.Hooks)
	}
}

// TestUpdateHookDeselectZCode covers dropping zcode: the entry goes, the rest
// of the config stays, the record goes with it — and a project that never
// had the hook never has its config read.
func TestUpdateHookDeselectZCode(t *testing.T) {
	t.Run("recorded: the entry goes", func(t *testing.T) {
		dir, files := installedZCode(t, true)
		writeDisk(t, dir, ZCodeConfig, `{"hooks":{"enabled":false,"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"},{"type":"command","command":"bonsai hook session-start","timeout":10}]}]}},"mcp":{"x":1}}`)
		res, err := runUpdate(t, dir, files, false, PlatformClaude)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.Conflicts != nil || res.HooksAdded != nil || res.HookNotes != nil {
			t.Errorf("Update = %+v, want no hook change, note, or conflict", res)
		}
		root := decodeHookConfig(t, readDisk(t, dir, ZCodeConfig))
		if groups := sessionStartOf(root); len(groups) != 1 {
			t.Errorf("SessionStart groups = %v, want the user's alone", groups)
		}
		if object(root, "hooks")["enabled"] != false || !reflect.DeepEqual(root["mcp"], decodeHookConfig(t, `{"x":1}`)) {
			t.Errorf(".zcode/config.json =\n%s\nwant enabled false and mcp kept", readDisk(t, dir, ZCodeConfig))
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude"}) {
			t.Errorf("manifest hooks = %v, want [claude]", m.Hooks)
		}
		claudeRoot := decodeHookConfig(t, readDisk(t, dir, ClaudeConfig))
		if len(sessionStartOfClaude(claudeRoot)) != 1 {
			t.Errorf(".claude/settings.json =\n%s\nwant the claude group kept", readDisk(t, dir, ClaudeConfig))
		}
	})

	t.Run("never recorded: the config is neither read nor written", func(t *testing.T) {
		// An install from before the hook, zcode included: its manifest has no
		// hooks record. Dropping zcode now must not so much as open the config.
		dir, files := installedZCode(t, true)
		writePlatformBaseline(t, dir, sha256Hex([]byte(HarnessBlock())),
			[]string{"claude", "zcode"}, FilterFiles(files, []Platform{PlatformClaude, PlatformZCode}))
		writeDisk(t, dir, ZCodeConfig, "not json")

		res, err := runUpdate(t, dir, files, false, PlatformClaude)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.Conflicts != nil || res.HooksAdded != nil || res.HookNotes != nil {
			t.Errorf("Update = %+v, want the hook left alone and no conflict", res)
		}
		if got := readDisk(t, dir, ZCodeConfig); got != "not json" {
			t.Errorf(".zcode/config.json = %q, want it untouched", got)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude"}) {
			t.Errorf("manifest hooks = %v, want [claude] adopted", m.Hooks)
		}
	})
}

// TestUpdateHookInvalidConfigWritesNothing covers the order on update: a bad
// hook config is an error raised before the first write — a modified asset
// stays modified even under --force, the manifest keeps its version. The
// config is read while zcode is selected and while it is only recorded.
func TestUpdateHookInvalidConfigWritesNothing(t *testing.T) {
	tests := []struct {
		name      string
		platforms []Platform
	}{
		{"zcode selected", nil},
		{"zcode recorded but dropped", []Platform{PlatformClaude}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, files := installedZCode(t, false)
			const edited = "local edit\n"
			editedPath := ".agents/skills/bonsai-code/SKILL.md"
			writeDisk(t, dir, editedPath, edited)
			writeDisk(t, dir, ZCodeConfig, `{"hooks":[]}`)
			before := snapshotTree(t, dir)

			_, err := runUpdate(t, dir, files, true, tt.platforms...)
			if err == nil || !strings.Contains(err.Error(), ZCodeConfig) {
				t.Fatalf("Update --force = %v, want an error naming .zcode/config.json", err)
			}
			if got := readDisk(t, dir, editedPath); got != edited {
				t.Errorf("the modified asset was overwritten: %q", got)
			}
			if after := snapshotTree(t, dir); !reflect.DeepEqual(before, after) {
				t.Errorf("a refused update changed the tree:\nbefore %v\nafter  %v", before, after)
			}
			if m := loadManifest(t, dir); m.Version != "v1" {
				t.Errorf("manifest version = %q, want v1", m.Version)
			}
		})
	}
}

// --- Claude Code ---

// wantClaudeFile is .claude/settings.json as registration writes it over a
// file that is missing or blank: keys sorted, two-space indented, the group
// carrying the matcher that leaves /clear out.
const wantClaudeFile = `{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "command": "bonsai hook session-start",
            "timeout": 10,
            "type": "command"
          }
        ],
        "matcher": "startup|resume|compact"
      }
    ]
  }
}
`

// sessionStartOfClaude returns the decoded SessionStart groups of a Claude
// Code settings file.
func sessionStartOfClaude(root map[string]any) []any {
	groups, _ := object(root, "hooks")["SessionStart"].([]any)
	return groups
}

func claudeConfigPath(dir string) string {
	return filepath.Join(dir, filepath.FromSlash(ClaudeConfig))
}

func TestHookClaudeRegisterCreatesFile(t *testing.T) {
	dir := t.TempDir()
	res, err := RegisterHook(dir, PlatformClaude)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if !res.Added || res.Notes != nil {
		t.Errorf("first pass = %+v, want Added and no notes", res)
	}
	if got := readDisk(t, dir, ClaudeConfig); got != wantClaudeFile {
		t.Errorf(".claude/settings.json =\n%s\nwant\n%s", got, wantClaudeFile)
	}
	if _, err := os.Stat(hookConfigPath(dir)); !os.IsNotExist(err) {
		t.Errorf("RegisterHook for claude created .zcode/config.json, stat err = %v", err)
	}
	if ok, err := HookRegistered(dir, PlatformClaude); err != nil || !ok {
		t.Errorf("HookRegistered = %v, %v; want true", ok, err)
	}

	// A second pass finds the entry and writes nothing — the file is read-only
	// to prove it.
	if err := os.Chmod(claudeConfigPath(dir), 0o444); err != nil {
		t.Fatal(err)
	}
	res, err = RegisterHook(dir, PlatformClaude)
	if err != nil {
		t.Fatalf("second RegisterHook: %v", err)
	}
	if res.Added || res.Notes != nil {
		t.Errorf("second pass = %+v, want nothing added and no notes", res)
	}
	if got := readDisk(t, dir, ClaudeConfig); got != wantClaudeFile {
		t.Errorf("second pass changed .claude/settings.json:\n%s", got)
	}
}

func TestHookClaudeRegisterBlankFile(t *testing.T) {
	for _, blank := range []struct{ name, content string }{
		{"empty", ""},
		{"whitespace", " \n\t\r\n"},
	} {
		t.Run(blank.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDisk(t, dir, ClaudeConfig, blank.content)
			res, err := RegisterHook(dir, PlatformClaude)
			if err != nil || !res.Added || res.Notes != nil {
				t.Fatalf("RegisterHook = %+v, %v; want Added and no notes", res, err)
			}
			if got := readDisk(t, dir, ClaudeConfig); got != wantClaudeFile {
				t.Errorf(".claude/settings.json =\n%s\nwant\n%s", got, wantClaudeFile)
			}
		})
	}
}

// TestHookClaudeRegisterPreservesOtherKeys covers the rest of the file: every
// other top-level key, other events, existing SessionStart groups, and the
// written form of numbers and strings come through as found; the new group is
// appended at the end.
func TestHookClaudeRegisterPreservesOtherKeys(t *testing.T) {
	dir := t.TempDir()
	const before = `{"model":"gpt&<p>","limits":{"a":1.0,"b":1e3,"c":123456789012345678901234567890,"d":-0.5,"e":9007199254740993},"ui":{"title":"<y & z>"},"z":1,"hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"echo pre"}]}],"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]},{"hooks":[{"type":"command","command":"echo yours"},{"type":"prompt","prompt":"hi"}]}]}}`
	writeDisk(t, dir, ClaudeConfig, before)

	res, err := RegisterHook(dir, PlatformClaude)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if !res.Added || res.Notes != nil {
		t.Errorf("RegisterHook = %+v, want Added and no notes", res)
	}

	after := readDisk(t, dir, ClaudeConfig)
	got, want := decodeHookConfig(t, after), decodeHookConfig(t, before)
	for key, v := range want {
		if key != "hooks" && !reflect.DeepEqual(got[key], v) {
			t.Errorf("%s = %v, want %v", key, got[key], v)
		}
	}
	if !reflect.DeepEqual(object(got, "hooks")["PreToolUse"], object(want, "hooks")["PreToolUse"]) {
		t.Errorf("the PreToolUse event changed:\n%s", after)
	}
	groups, groupsWant := sessionStartOfClaude(got), sessionStartOfClaude(want)
	if len(groups) != len(groupsWant)+1 {
		t.Fatalf("%d SessionStart groups, want %d", len(groups), len(groupsWant)+1)
	}
	for i := range groupsWant {
		if !reflect.DeepEqual(groups[i], groupsWant[i]) {
			t.Errorf("group %d = %v, want %v", i, groups[i], groupsWant[i])
		}
	}
	if added := groups[len(groupsWant)]; !reflect.DeepEqual(added, decodeHookConfig(t, `{"matcher":"startup|resume|compact","hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]}`)) {
		t.Errorf("the appended group = %v", added)
	}
	for _, literal := range []string{
		`"a": 1.0`, `"b": 1e3`, `"c": 123456789012345678901234567890`, `"e": 9007199254740993`,
		`"model": "gpt&<p>"`, `"title": "<y & z>"`, `"command": "echo mine"`, `"command": "echo pre"`,
	} {
		if !strings.Contains(after, literal) {
			t.Errorf(".claude/settings.json lost %q:\n%s", literal, after)
		}
	}
	for _, escaped := range []string{`\u003c`, `\u003e`, `\u0026`, `1e+03`} {
		if strings.Contains(after, escaped) {
			t.Errorf(".claude/settings.json holds %q, want the original spelling:\n%s", escaped, after)
		}
	}
}

// TestHookClaudeExistingEntryUntouched covers the entry already there — even
// with extra fields or a different matcher: recognized by its command, left
// exactly as found, and the file is not rewritten.
func TestHookClaudeExistingEntryUntouched(t *testing.T) {
	for _, tt := range []struct{ name, before string }{
		{
			"extra fields and different matcher",
			`{"hooks":{"SessionStart":[{"matcher":"startup","hooks":[{"timeout":10,"command":"bonsai hook session-start","type":"command","statusMessage":"bonsai"}]}]},"x":1}`,
		},
		{
			"beside another entry in its group",
			`{"hooks":{"SessionStart":[{"matcher":"startup|resume|compact","hooks":[{"type":"command","command":"echo mine"},{"type":"command","command":"bonsai hook session-start","timeout":10}]}]}}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDisk(t, dir, ClaudeConfig, tt.before)
			if err := os.Chmod(claudeConfigPath(dir), 0o444); err != nil {
				t.Fatal(err)
			}
			if ok, err := HookRegistered(dir, PlatformClaude); err != nil || !ok {
				t.Fatalf("HookRegistered = %v, %v; want true", ok, err)
			}
			res, err := RegisterHook(dir, PlatformClaude)
			if err != nil {
				t.Fatalf("RegisterHook: %v", err)
			}
			if res.Added || res.Notes != nil {
				t.Errorf("RegisterHook = %+v, want nothing added and no notes", res)
			}
			if got := readDisk(t, dir, ClaudeConfig); got != tt.before {
				t.Errorf("a file needing no change was rewritten:\n%s", got)
			}
		})
	}
}

// TestHookClaudeProcessEntryNotOurs: Claude Code does not run process entries,
// so the ZCode hand-written form is someone else's and the command entry is
// added beside it.
func TestHookClaudeProcessEntryNotOurs(t *testing.T) {
	dir := t.TempDir()
	const process = `{"type":"process","command":"bonsai","args":["hook","session-start"]}`
	writeDisk(t, dir, ClaudeConfig, `{"hooks":{"SessionStart":[{"hooks":[`+process+`]}]}}`)
	if ok, err := HookRegistered(dir, PlatformClaude); err != nil || ok {
		t.Fatalf("HookRegistered = %v, %v; want false", ok, err)
	}
	res, err := RegisterHook(dir, PlatformClaude)
	if err != nil || !res.Added {
		t.Fatalf("RegisterHook = %+v, %v; want Added", res, err)
	}
	groups := sessionStartOfClaude(decodeHookConfig(t, readDisk(t, dir, ClaudeConfig)))
	if len(groups) != 2 {
		t.Errorf("%d SessionStart groups, want the process group and ours", len(groups))
	}
	if ok, err := HookRegistered(dir, PlatformClaude); err != nil || !ok {
		t.Errorf("HookRegistered after register = %v, %v; want true", ok, err)
	}
}

func TestHookClaudeDisableAllHooksNote(t *testing.T) {
	t.Run("true stays true, with the note", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ClaudeConfig, `{"disableAllHooks":true,"hooks":{"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]}]}}`)
		res, err := RegisterHook(dir, PlatformClaude)
		if err != nil || !res.Added || !reflect.DeepEqual(res.Notes, []string{hookClaudeOffNote}) {
			t.Fatalf("RegisterHook = %+v, %v; want Added and the off note", res, err)
		}
		after := readDisk(t, dir, ClaudeConfig)
		if !strings.Contains(after, `"disableAllHooks": true`) {
			t.Errorf("disableAllHooks was not kept true:\n%s", after)
		}

		// The entry is there now, but the pass reports the switch being off
		// every time, like ZCode's hooks.enabled note.
		res, err = RegisterHook(dir, PlatformClaude)
		if err != nil || res.Added || !reflect.DeepEqual(res.Notes, []string{hookClaudeOffNote}) {
			t.Errorf("second RegisterHook = %+v, %v; want nothing added and the off note", res, err)
		}
	})

	t.Run("false or absent: no note and not written", func(t *testing.T) {
		for _, before := range []string{
			`{"disableAllHooks":false,"x":1}`,
			`{"x":1}`,
		} {
			dir := t.TempDir()
			writeDisk(t, dir, ClaudeConfig, before)
			res, err := RegisterHook(dir, PlatformClaude)
			if err != nil || !res.Added || res.Notes != nil {
				t.Errorf("RegisterHook(%s) = %+v, %v; want Added and no notes", before, res, err)
			}
			after := readDisk(t, dir, ClaudeConfig)
			if strings.Contains(before, "disableAllHooks") != strings.Contains(after, "disableAllHooks") {
				t.Errorf("disableAllHooks presence changed:\n%s", after)
			}
			if !strings.Contains(before, "disableAllHooks") && strings.Contains(after, "disableAllHooks") {
				t.Errorf("disableAllHooks was written:\n%s", after)
			}
		}
	})

	t.Run("other values untouched", func(t *testing.T) {
		dir := t.TempDir()
		const before = `{"disableAllHooks":"yes","x":[1.0,{"y":"<&>"}]}`
		writeDisk(t, dir, ClaudeConfig, before)
		res, err := RegisterHook(dir, PlatformClaude)
		if err != nil || !res.Added || res.Notes != nil {
			t.Fatalf("RegisterHook = %+v, %v; want Added and no notes", res, err)
		}
		after := readDisk(t, dir, ClaudeConfig)
		got, want := decodeHookConfig(t, after), decodeHookConfig(t, before)
		for key, v := range want {
			if !reflect.DeepEqual(got[key], v) {
				t.Errorf("%s = %v, want %v", key, got[key], v)
			}
		}
		if !strings.Contains(after, `"x": [`) || !strings.Contains(after, "1.0") || !strings.Contains(after, `"<&>"`) {
			t.Errorf("values were rewritten:\n%s", after)
		}
	})
}

func TestHookClaudeUnregister(t *testing.T) {
	dir := t.TempDir()
	const before = `{"disableAllHooks":true,"hooks":{"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]},{"matcher":"other","hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]},{"matcher":"startup|resume|compact","hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10},{"type":"command","command":"echo yours"}]}],"PreToolUse":[{"hooks":[{"type":"command","command":"echo pre"}]}]},"mcp":{"servers":{"x":1.0}}}`
	writeDisk(t, dir, ClaudeConfig, before)

	removed, err := UnregisterHook(dir, PlatformClaude)
	if err != nil || !removed {
		t.Fatalf("UnregisterHook = %v, %v; want removed", removed, err)
	}
	after := readDisk(t, dir, ClaudeConfig)
	got, want := decodeHookConfig(t, after), decodeHookConfig(t, before)
	wantGroups := decodeJSON(t, `[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]},{"matcher":"startup|resume|compact","hooks":[{"type":"command","command":"echo yours"}]}]`)
	if have := object(got, "hooks")["SessionStart"]; !reflect.DeepEqual(have, wantGroups) {
		t.Errorf("SessionStart groups = %v, want %v", have, wantGroups)
	}
	if !reflect.DeepEqual(object(got, "hooks")["PreToolUse"], object(want, "hooks")["PreToolUse"]) {
		t.Errorf("the PreToolUse event changed:\n%s", after)
	}
	if !reflect.DeepEqual(got["mcp"], want["mcp"]) {
		t.Errorf("mcp = %v, want %v", got["mcp"], want["mcp"])
	}
	if object(got, "hooks")["disableAllHooks"] != nil || got["disableAllHooks"] != true {
		t.Errorf("disableAllHooks = %v, want true kept at the root", got["disableAllHooks"])
	}
	if !strings.Contains(after, `"x": 1.0`) {
		t.Errorf("the number lost its spelling:\n%s", after)
	}
	if ok, err := HookRegistered(dir, PlatformClaude); err != nil || ok {
		t.Errorf("HookRegistered = %v, %v; want false", ok, err)
	}

	// Nothing of ours is left: a second pass removes nothing and writes nothing.
	if err := os.Chmod(claudeConfigPath(dir), 0o444); err != nil {
		t.Fatal(err)
	}
	if removed, err := UnregisterHook(dir, PlatformClaude); err != nil || removed {
		t.Errorf("second UnregisterHook = %v, %v; want nothing removed", removed, err)
	}
	if got := readDisk(t, dir, ClaudeConfig); got != after {
		t.Errorf("a file needing no change was rewritten:\n%s", got)
	}
}

// TestHookClaudeUnregisterOwnFile covers taking the entry out of the file
// registration itself created: the group goes with it, the array and the
// hooks object stay.
func TestHookClaudeUnregisterOwnFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := RegisterHook(dir, PlatformClaude); err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	removed, err := UnregisterHook(dir, PlatformClaude)
	if err != nil || !removed {
		t.Fatalf("UnregisterHook = %v, %v; want removed", removed, err)
	}
	root := decodeHookConfig(t, readDisk(t, dir, ClaudeConfig))
	if groups := sessionStartOfClaude(root); len(groups) != 0 {
		t.Errorf("SessionStart groups = %v, want none", groups)
	}
	if object(root, "hooks") == nil {
		t.Errorf("the hooks object was removed:\n%s", readDisk(t, dir, ClaudeConfig))
	}

	t.Run("missing file", func(t *testing.T) {
		dir := t.TempDir()
		if removed, err := UnregisterHook(dir, PlatformClaude); err != nil || removed {
			t.Errorf("UnregisterHook = %v, %v; want nothing removed", removed, err)
		}
		if _, err := os.Stat(claudeConfigPath(dir)); !os.IsNotExist(err) {
			t.Errorf("UnregisterHook created .claude/settings.json, stat err = %v", err)
		}
	})
}

// TestHookClaudeConfigInvalid covers what is refused: the file is not one JSON
// document of the shape the hook needs. Every entry point errors, naming the
// file, and the file stays as it was.
func TestHookClaudeConfigInvalid(t *testing.T) {
	for _, tt := range []struct{ name, content, wantErr string }{
		{"not json", "not json", "parsing .claude/settings.json"},
		{"truncated", `{"hooks":{`, "parsing .claude/settings.json"},
		{"two documents", `{} {}`, "parsing .claude/settings.json"},
		{"trailing junk", "{}\njunk", "parsing .claude/settings.json"},
		{"trailing closing brace", `{"hooks":{}}}`, "parsing .claude/settings.json"},
		{"root is an array", `[{"hooks":{}}]`, "the top level must be a JSON object"},
		{"root is a string", `"hooks"`, "the top level must be a JSON object"},
		{"hooks is an array", `{"hooks":[]}`, "hooks must be an object"},
		{"hooks is null", `{"hooks":null}`, "hooks must be an object"},
		{"SessionStart is an object", `{"hooks":{"SessionStart":{}}}`, "hooks.SessionStart must be an array"},
		{"SessionStart is null", `{"hooks":{"SessionStart":null}}`, "hooks.SessionStart must be an array"},
		{"SessionStart is a string", `{"hooks":{"SessionStart":"x"}}`, "hooks.SessionStart must be an array"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDisk(t, dir, ClaudeConfig, tt.content)
			before := readDisk(t, dir, ClaudeConfig)

			if _, err := RegisterHook(dir, PlatformClaude); err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("RegisterHook = %v, want an error containing %q", err, tt.wantErr)
			}
			if _, err := HookRegistered(dir, PlatformClaude); err == nil || !strings.Contains(err.Error(), ClaudeConfig) {
				t.Errorf("HookRegistered = %v, want an error naming the file", err)
			}
			if _, err := UnregisterHook(dir, PlatformClaude); err == nil || !strings.Contains(err.Error(), ClaudeConfig) {
				t.Errorf("UnregisterHook = %v, want an error naming the file", err)
			}
			if after := readDisk(t, dir, ClaudeConfig); after != before {
				t.Errorf("an invalid .claude/settings.json was rewritten:\n%s", after)
			}
		})
	}
}

// TestInitInvalidClaudeConfigWritesNothing covers the read-before-write order
// for Claude Code: a bad .claude/settings.json stops init before any asset,
// link, or manifest is written — even when zcode would also register.
func TestInitInvalidClaudeConfigWritesNothing(t *testing.T) {
	t.Run("claude alone", func(t *testing.T) {
		dir := t.TempDir()
		writeDisk(t, dir, ClaudeConfig, "not json")
		_, err := Init(dir, "vtest", []Platform{PlatformClaude})
		if err == nil || !strings.Contains(err.Error(), ClaudeConfig) {
			t.Fatalf("Init = %v, want an error naming .claude/settings.json", err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].Name() != ".claude" {
			names := make([]string, len(entries))
			for i, e := range entries {
				names[i] = e.Name()
			}
			t.Errorf("a refused init left %v behind, want only .claude", names)
		}
		if sub, err := os.ReadDir(filepath.Join(dir, ".claude")); err != nil || len(sub) != 1 || sub[0].Name() != "settings.json" {
			t.Errorf(".claude holds more than the settings: %v (%v)", sub, err)
		}
	})

	t.Run("claude and zcode", func(t *testing.T) {
		dir := t.TempDir()
		const zcodeBefore = `{"hooks":{"enabled":true,"events":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}}`
		writeDisk(t, dir, ClaudeConfig, `{"hooks":[]}`)
		writeDisk(t, dir, ZCodeConfig, zcodeBefore)
		before := snapshotTree(t, dir)
		_, err := Init(dir, "vtest", []Platform{PlatformClaude, PlatformZCode})
		if err == nil || !strings.Contains(err.Error(), ClaudeConfig) {
			t.Fatalf("Init = %v, want an error naming .claude/settings.json", err)
		}
		if after := snapshotTree(t, dir); !reflect.DeepEqual(before, after) {
			t.Errorf("a refused init changed the tree:\nbefore %v\nafter  %v", before, after)
		}
		if got := readDisk(t, dir, ZCodeConfig); got != zcodeBefore {
			t.Errorf(".zcode/config.json = %q, want it untouched", got)
		}
	})
}

// installedClaude is a project init'ed for claude with the asset set Update
// needs.
func installedClaude(t *testing.T) (dir string, files []File) {
	t.Helper()
	dir = t.TempDir()
	if _, err := Init(dir, "v1", []Platform{PlatformClaude}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	files, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	return dir, files
}

// TestUpdateHookClaudeLifecycle covers Claude Code's side of update: a clean
// pass, an old manifest adopting or upgrading, the removed-entry conflict and
// --force, and dropping claude taking the entry back out.
func TestUpdateHookClaudeLifecycle(t *testing.T) {
	t.Run("clean pass is idempotent", func(t *testing.T) {
		dir, files := installedClaude(t)
		before := readDisk(t, dir, ClaudeConfig)
		res, err := runUpdate(t, dir, files, false)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.HooksAdded != nil || res.HookNotes != nil || res.Conflicts != nil {
			t.Errorf("Update = %+v, want no hook change, note, or conflict", res)
		}
		if got := readDisk(t, dir, ClaudeConfig); got != before {
			t.Errorf(".claude/settings.json changed:\n%s", got)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude"}) {
			t.Errorf("manifest hooks = %v, want [claude]", m.Hooks)
		}
	})

	t.Run("adopted from an old manifest", func(t *testing.T) {
		dir, files := installedClaude(t)
		writePlatformBaseline(t, dir, sha256Hex([]byte(HarnessBlock())), []string{"claude"}, files)
		before := readDisk(t, dir, ClaudeConfig)
		res, err := runUpdate(t, dir, files, false)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.HooksAdded != nil || res.HookNotes != nil || res.Conflicts != nil {
			t.Errorf("Update = %+v, want no hook change, note, or conflict", res)
		}
		if got := readDisk(t, dir, ClaudeConfig); got != before {
			t.Errorf(".claude/settings.json changed:\n%s", got)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude"}) {
			t.Errorf("manifest hooks = %v, want [claude] adopted", m.Hooks)
		}
	})

	t.Run("upgrade adds the entry", func(t *testing.T) {
		dir, files := installedClaude(t)
		writePlatformBaseline(t, dir, sha256Hex([]byte(HarnessBlock())), []string{"claude"}, files)
		const before = `{"theme":"dark","hooks":{"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]}]}}`
		writeDisk(t, dir, ClaudeConfig, before)
		res, err := runUpdate(t, dir, files, false)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.Conflicts != nil || !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformClaude}) || res.HookNotes != nil {
			t.Errorf("Update = %+v, want the hook added and no conflict", res)
		}
		after := readDisk(t, dir, ClaudeConfig)
		got := decodeHookConfig(t, after)
		if got["theme"] != "dark" || len(sessionStartOfClaude(got)) != 2 || !strings.Contains(after, `"matcher": "startup|resume|compact"`) {
			t.Errorf(".claude/settings.json =\n%s\nwant the user's group, theme, and ours appended", after)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude"}) {
			t.Errorf("manifest hooks = %v, want [claude]", m.Hooks)
		}
	})

	t.Run("removed by hand: conflict, then force", func(t *testing.T) {
		dir, files := installedClaude(t)
		const removed = `{"hooks":{"SessionStart":[]}}`
		writeDisk(t, dir, ClaudeConfig, removed)
		for _, attempt := range []string{"first", "rerun"} {
			res, err := runUpdate(t, dir, files, false)
			if err != nil {
				t.Fatalf("%s Update: %v", attempt, err)
			}
			if !reflect.DeepEqual(res.Conflicts, []string{ClaudeConfig}) || res.HooksAdded != nil {
				t.Errorf("%s Update = %+v, want the conflict and nothing added", attempt, res)
			}
			if got := readDisk(t, dir, ClaudeConfig); got != removed {
				t.Errorf("%s: the deleted entry was put back without --force:\n%s", attempt, got)
			}
			if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude"}) {
				t.Errorf("%s: manifest hooks = %v, want [claude] kept", attempt, m.Hooks)
			}
		}
		res, err := runUpdate(t, dir, files, true)
		if err != nil {
			t.Fatalf("Update --force: %v", err)
		}
		if res.Conflicts != nil || !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformClaude}) {
			t.Errorf("forced Update = %+v, want no conflict and the hook added", res)
		}
		if got := readDisk(t, dir, ClaudeConfig); got != wantClaudeFile {
			t.Errorf(".claude/settings.json after --force =\n%s\nwant\n%s", got, wantClaudeFile)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"claude"}) {
			t.Errorf("manifest hooks = %v, want [claude]", m.Hooks)
		}
	})

	t.Run("deselected: the entry goes", func(t *testing.T) {
		dir, files := installedClaude(t)
		const before = `{"theme":"dark","disableAllHooks":true,"hooks":{"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]},{"matcher":"startup|resume|compact","hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]}],"PreToolUse":[{"hooks":[{"type":"command","command":"echo pre"}]}]}}`
		writeDisk(t, dir, ClaudeConfig, before)
		res, err := runUpdate(t, dir, files, false, PlatformCodex)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.Conflicts != nil || res.HooksAdded != nil || res.HookNotes != nil {
			t.Errorf("Update = %+v, want no hook change, note, or conflict", res)
		}
		after := readDisk(t, dir, ClaudeConfig)
		root := decodeHookConfig(t, after)
		if root["theme"] != "dark" || root["disableAllHooks"] != true {
			t.Errorf(".claude/settings.json =\n%s\nwant theme and disableAllHooks kept", after)
		}
		wantGroups := decodeJSON(t, `[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]}]`)
		if !reflect.DeepEqual(sessionStartOfClaude(root), wantGroups) {
			t.Errorf("SessionStart groups = %v, want %v", sessionStartOfClaude(root), wantGroups)
		}
		if !reflect.DeepEqual(object(root, "hooks")["PreToolUse"], decodeJSON(t, `[{"hooks":[{"type":"command","command":"echo pre"}]}]`)) {
			t.Errorf("PreToolUse changed:\n%s", after)
		}
		if data, err := os.ReadFile(filepath.Join(dir, ".bonsai", "assets.json")); err != nil || strings.Contains(string(data), `"hooks"`) {
			t.Errorf("manifest still records hooks: %s (%v)", data, err)
		}
	})
}

// TestUpdateHookClaudeInvalidWritesNothing covers the order on update for
// Claude Code: a bad .claude/settings.json errors before the first write, so
// neither the claude nor the zcode config changes — whether claude is still
// selected or only recorded.
func TestUpdateHookClaudeInvalidWritesNothing(t *testing.T) {
	for _, tt := range []struct {
		name      string
		platforms []Platform
	}{
		{"claude selected", nil},
		{"claude recorded but dropped", []Platform{PlatformZCode}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if _, err := Init(dir, "v1", []Platform{PlatformClaude, PlatformZCode}); err != nil {
				t.Fatalf("Init: %v", err)
			}
			files, err := Manifest()
			if err != nil {
				t.Fatal(err)
			}
			const edited = "local edit\n"
			editedPath := ".agents/skills/bonsai-code/SKILL.md"
			writeDisk(t, dir, editedPath, edited)
			writeDisk(t, dir, ClaudeConfig, `{"hooks":[]}`)
			zcodeBefore := readDisk(t, dir, ZCodeConfig)
			before := snapshotTree(t, dir)

			_, err = runUpdate(t, dir, files, true, tt.platforms...)
			if err == nil || !strings.Contains(err.Error(), ClaudeConfig) {
				t.Fatalf("Update --force = %v, want an error naming .claude/settings.json", err)
			}
			if got := readDisk(t, dir, editedPath); got != edited {
				t.Errorf("the modified asset was overwritten: %q", got)
			}
			if after := snapshotTree(t, dir); !reflect.DeepEqual(before, after) {
				t.Errorf("a refused update changed the tree:\nbefore %v\nafter  %v", before, after)
			}
			if got := readDisk(t, dir, ZCodeConfig); got != zcodeBefore {
				t.Errorf(".zcode/config.json = %q, want it untouched", got)
			}
			if m := loadManifest(t, dir); m.Version != "v1" {
				t.Errorf("manifest version = %q, want v1", m.Version)
			}
		})
	}
}

// --- MiniMax Code ---

// wantMCodeFile is .minimax/hooks.json as registration writes it over a file
// that is missing or blank: keys sorted, two-space indented, our entry alone —
// no enabled switch and no events level.
const wantMCodeFile = `{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "command": "bonsai hook session-start",
            "timeout": 10,
            "type": "command"
          }
        ]
      }
    ]
  }
}
`

// sessionStartOfMCode returns the decoded SessionStart groups of an MCode
// hooks file.
func sessionStartOfMCode(root map[string]any) []any {
	groups, _ := object(root, "hooks")["SessionStart"].([]any)
	return groups
}

func mcodeConfigPath(dir string) string {
	return filepath.Join(dir, filepath.FromSlash(MCodeConfig))
}

func TestHookMCodeRegisterCreatesFile(t *testing.T) {
	dir := t.TempDir()
	res, err := RegisterHook(dir, PlatformMCode)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if !res.Added || res.Notes != nil {
		t.Errorf("first pass = %+v, want Added and no notes", res)
	}
	if got := readDisk(t, dir, MCodeConfig); got != wantMCodeFile {
		t.Errorf(".minimax/hooks.json =\n%s\nwant\n%s", got, wantMCodeFile)
	}
	for _, rel := range []string{ZCodeConfig, ClaudeConfig} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("RegisterHook for mcode created %s, stat err = %v", rel, err)
		}
	}
	if ok, err := HookRegistered(dir, PlatformMCode); err != nil || !ok {
		t.Errorf("HookRegistered = %v, %v; want true", ok, err)
	}

	// A second pass finds the entry and writes nothing — the file is read-only
	// to prove it.
	if err := os.Chmod(mcodeConfigPath(dir), 0o444); err != nil {
		t.Fatal(err)
	}
	res, err = RegisterHook(dir, PlatformMCode)
	if err != nil {
		t.Fatalf("second RegisterHook: %v", err)
	}
	if res.Added || res.Notes != nil {
		t.Errorf("second pass = %+v, want nothing added and no notes", res)
	}
	if got := readDisk(t, dir, MCodeConfig); got != wantMCodeFile {
		t.Errorf("second pass changed .minimax/hooks.json:\n%s", got)
	}
}

func TestHookMCodeRegisterBlankFile(t *testing.T) {
	for _, blank := range []struct{ name, content string }{
		{"empty", ""},
		{"whitespace", " \n\t\r\n"},
	} {
		t.Run(blank.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDisk(t, dir, MCodeConfig, blank.content)
			res, err := RegisterHook(dir, PlatformMCode)
			if err != nil || !res.Added || res.Notes != nil {
				t.Fatalf("RegisterHook = %+v, %v; want Added and no notes", res, err)
			}
			if got := readDisk(t, dir, MCodeConfig); got != wantMCodeFile {
				t.Errorf(".minimax/hooks.json =\n%s\nwant\n%s", got, wantMCodeFile)
			}
		})
	}
}

// TestHookMCodeRegisterPreservesOtherKeys covers the rest of the file: every
// other top-level key — a top-level enabled included — other events, existing
// SessionStart groups, and the written form of numbers and strings come
// through as found; the new group is appended at the end and no events level
// or hooks.enabled is invented.
func TestHookMCodeRegisterPreservesOtherKeys(t *testing.T) {
	dir := t.TempDir()
	const before = `{"model":"gpt&<p>","enabled":false,"limits":{"a":1.0,"b":1e3,"c":123456789012345678901234567890,"d":-0.5,"e":9007199254740993},"ui":{"title":"<y & z>"},"z":1,"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}],"SessionStart":[{"matcher":"startup","hooks":[{"type":"command","command":"echo mine"}]},{"hooks":[{"type":"command","command":"echo yours"},{"type":"prompt","prompt":"hi"}]}]}}`
	writeDisk(t, dir, MCodeConfig, before)

	res, err := RegisterHook(dir, PlatformMCode)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if !res.Added || res.Notes != nil {
		t.Errorf("RegisterHook = %+v, want Added and no notes", res)
	}

	after := readDisk(t, dir, MCodeConfig)
	got, want := decodeHookConfig(t, after), decodeHookConfig(t, before)
	for key, v := range want {
		if key != "hooks" && !reflect.DeepEqual(got[key], v) {
			t.Errorf("%s = %v, want %v", key, got[key], v)
		}
	}
	if !reflect.DeepEqual(object(got, "hooks")["Stop"], object(want, "hooks")["Stop"]) {
		t.Errorf("the Stop event changed:\n%s", after)
	}
	if _, has := object(got, "hooks")["events"]; has {
		t.Errorf("registering invented a hooks.events level:\n%s", after)
	}
	if _, has := object(got, "hooks")["enabled"]; has {
		t.Errorf("registering invented a hooks.enabled switch:\n%s", after)
	}
	groups, groupsWant := sessionStartOfMCode(got), sessionStartOfMCode(want)
	if len(groups) != len(groupsWant)+1 {
		t.Fatalf("%d SessionStart groups, want %d", len(groups), len(groupsWant)+1)
	}
	for i := range groupsWant {
		if !reflect.DeepEqual(groups[i], groupsWant[i]) {
			t.Errorf("group %d = %v, want %v", i, groups[i], groupsWant[i])
		}
	}
	if added := groups[len(groupsWant)]; !reflect.DeepEqual(added, decodeHookConfig(t, `{"hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]}`)) {
		t.Errorf("the appended group = %v", added)
	}
	for _, literal := range []string{
		`"a": 1.0`, `"b": 1e3`, `"c": 123456789012345678901234567890`, `"e": 9007199254740993`,
		`"enabled": false`, `"model": "gpt&<p>"`, `"title": "<y & z>"`, `"command": "echo stop"`,
	} {
		if !strings.Contains(after, literal) {
			t.Errorf(".minimax/hooks.json lost %q:\n%s", literal, after)
		}
	}
	for _, escaped := range []string{`\u003c`, `\u003e`, `\u0026`, `1e+03`} {
		if strings.Contains(after, escaped) {
			t.Errorf(".minimax/hooks.json holds %q, want the original spelling:\n%s", escaped, after)
		}
	}
}

func TestHookMCodeRegisterEnabledFalseUntouched(t *testing.T) {
	dir := t.TempDir()
	writeDisk(t, dir, MCodeConfig, `{"enabled":false}`)
	res, err := RegisterHook(dir, PlatformMCode)
	if err != nil || !res.Added || res.Notes != nil {
		t.Fatalf("RegisterHook = %+v, %v; want Added and no notes", res, err)
	}
	after := readDisk(t, dir, MCodeConfig)
	if !strings.Contains(after, `"enabled": false`) || strings.Contains(after, `"enabled": true`) {
		t.Errorf("the top-level enabled was changed:\n%s", after)
	}
	if _, has := object(decodeHookConfig(t, after), "hooks")["enabled"]; has {
		t.Errorf("registering invented a hooks.enabled switch:\n%s", after)
	}
}

// TestHookMCodeExistingEntryUntouched covers the entry already there — even
// with extra fields: recognized by its command, left exactly as found, and
// the file is not rewritten.
func TestHookMCodeExistingEntryUntouched(t *testing.T) {
	dir := t.TempDir()
	const before = `{"hooks":{"SessionStart":[{"hooks":[{"timeout":10,"command":"bonsai hook session-start","type":"command","statusMessage":"bonsai"}]}]},"x":1}`
	writeDisk(t, dir, MCodeConfig, before)
	if err := os.Chmod(mcodeConfigPath(dir), 0o444); err != nil {
		t.Fatal(err)
	}
	if ok, err := HookRegistered(dir, PlatformMCode); err != nil || !ok {
		t.Fatalf("HookRegistered = %v, %v; want true", ok, err)
	}
	res, err := RegisterHook(dir, PlatformMCode)
	if err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	if res.Added || res.Notes != nil {
		t.Errorf("RegisterHook = %+v, want nothing added and no notes", res)
	}
	if got := readDisk(t, dir, MCodeConfig); got != before {
		t.Errorf("a file needing no change was rewritten:\n%s", got)
	}
}

// TestHookMCodeProcessEntryNotOurs: MCode has no process handler form, so a
// hand-written process entry is someone else's — never counted as ours, left
// in place when registering and not deleted when unregistering.
func TestHookMCodeProcessEntryNotOurs(t *testing.T) {
	dir := t.TempDir()
	const process = `{"type":"process","command":"bonsai","args":["hook","session-start"]}`
	writeDisk(t, dir, MCodeConfig, `{"hooks":{"SessionStart":[{"hooks":[`+process+`]}]}}`)
	if ok, err := HookRegistered(dir, PlatformMCode); err != nil || ok {
		t.Fatalf("HookRegistered = %v, %v; want false", ok, err)
	}
	res, err := RegisterHook(dir, PlatformMCode)
	if err != nil || !res.Added {
		t.Fatalf("RegisterHook = %+v, %v; want Added", res, err)
	}
	groups := sessionStartOfMCode(decodeHookConfig(t, readDisk(t, dir, MCodeConfig)))
	if len(groups) != 2 {
		t.Errorf("%d SessionStart groups, want the process group and ours", len(groups))
	}
	if ok, err := HookRegistered(dir, PlatformMCode); err != nil || !ok {
		t.Errorf("HookRegistered after register = %v, %v; want true", ok, err)
	}

	removed, err := UnregisterHook(dir, PlatformMCode)
	if err != nil || !removed {
		t.Fatalf("UnregisterHook = %v, %v; want removed", removed, err)
	}
	root := decodeHookConfig(t, readDisk(t, dir, MCodeConfig))
	groups = sessionStartOfMCode(root)
	if len(groups) != 1 {
		t.Fatalf("%d SessionStart groups after unregister, want the process group alone", len(groups))
	}
	entries, _ := groups[0].(map[string]any)["hooks"].([]any)
	if len(entries) != 1 || !reflect.DeepEqual(entries[0], decodeHookConfig(t, process)) {
		t.Errorf("the process entry was not left alone: %v", entries)
	}
	if ok, err := HookRegistered(dir, PlatformMCode); err != nil || ok {
		t.Errorf("HookRegistered after unregister = %v, %v; want false", ok, err)
	}
}

func TestHookMCodeUnregister(t *testing.T) {
	dir := t.TempDir()
	const before = `{"enabled":false,"hooks":{"SessionStart":[{"matcher":"a","hooks":[{"type":"command","command":"echo mine"}]},{"hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]},{"hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10},{"type":"command","command":"echo yours"}]}],"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}]},"mcp":{"servers":{"x":1.0}}}`
	writeDisk(t, dir, MCodeConfig, before)

	removed, err := UnregisterHook(dir, PlatformMCode)
	if err != nil || !removed {
		t.Fatalf("UnregisterHook = %v, %v; want removed", removed, err)
	}
	after := readDisk(t, dir, MCodeConfig)
	got, want := decodeHookConfig(t, after), decodeHookConfig(t, before)
	wantGroups := decodeJSON(t, `[{"matcher":"a","hooks":[{"type":"command","command":"echo mine"}]},{"hooks":[{"type":"command","command":"echo yours"}]}]`)
	if have := sessionStartOfMCode(got); !reflect.DeepEqual(have, wantGroups) {
		t.Errorf("SessionStart groups = %v, want %v", have, wantGroups)
	}
	if !reflect.DeepEqual(object(got, "hooks")["Stop"], object(want, "hooks")["Stop"]) {
		t.Errorf("the Stop event changed:\n%s", after)
	}
	if !reflect.DeepEqual(got["mcp"], want["mcp"]) {
		t.Errorf("mcp = %v, want %v", got["mcp"], want["mcp"])
	}
	if got["enabled"] != false {
		t.Errorf("top-level enabled = %v, want false kept", got["enabled"])
	}
	if !reflect.DeepEqual(object(got, "hooks")["SessionStart"], wantGroups) {
		t.Errorf("the session array was not reshaped as expected:\n%s", after)
	}
	if !strings.Contains(after, `"x": 1.0`) {
		t.Errorf("the number lost its spelling:\n%s", after)
	}
	if ok, err := HookRegistered(dir, PlatformMCode); err != nil || ok {
		t.Errorf("HookRegistered = %v, %v; want false", ok, err)
	}

	// Nothing of ours is left: a second pass removes nothing and writes nothing.
	if err := os.Chmod(mcodeConfigPath(dir), 0o444); err != nil {
		t.Fatal(err)
	}
	if removed, err := UnregisterHook(dir, PlatformMCode); err != nil || removed {
		t.Errorf("second UnregisterHook = %v, %v; want nothing removed", removed, err)
	}
	if got := readDisk(t, dir, MCodeConfig); got != after {
		t.Errorf("a file needing no change was rewritten:\n%s", got)
	}
}

// TestHookMCodeUnregisterOwnFile covers taking the entry out of the file
// registration itself created: the group goes with it, the array and the
// hooks object stay, and no enabled switch appears.
func TestHookMCodeUnregisterOwnFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := RegisterHook(dir, PlatformMCode); err != nil {
		t.Fatalf("RegisterHook: %v", err)
	}
	removed, err := UnregisterHook(dir, PlatformMCode)
	if err != nil || !removed {
		t.Fatalf("UnregisterHook = %v, %v; want removed", removed, err)
	}
	root := decodeHookConfig(t, readDisk(t, dir, MCodeConfig))
	if groups := sessionStartOfMCode(root); len(groups) != 0 {
		t.Errorf("SessionStart groups = %v, want none", groups)
	}
	if object(root, "hooks") == nil {
		t.Errorf("the hooks object was removed:\n%s", readDisk(t, dir, MCodeConfig))
	}
	if _, has := object(root, "hooks")["enabled"]; has {
		t.Errorf("hooks.enabled was invented:\n%s", readDisk(t, dir, MCodeConfig))
	}

	t.Run("missing file", func(t *testing.T) {
		dir := t.TempDir()
		if removed, err := UnregisterHook(dir, PlatformMCode); err != nil || removed {
			t.Errorf("UnregisterHook = %v, %v; want nothing removed", removed, err)
		}
		if _, err := os.Stat(mcodeConfigPath(dir)); !os.IsNotExist(err) {
			t.Errorf("UnregisterHook created .minimax/hooks.json, stat err = %v", err)
		}
	})
}

// TestHookMCodeConfigInvalid covers what is refused: the file is not one JSON
// document of the shape the hook needs. Every entry point errors, naming
// .minimax/hooks.json, and the file stays as it was.
func TestHookMCodeConfigInvalid(t *testing.T) {
	for _, tt := range []struct{ name, content, wantErr string }{
		{"not json", "not json", "parsing .minimax/hooks.json"},
		{"truncated", `{"hooks":{`, "parsing .minimax/hooks.json"},
		{"two documents", `{} {}`, "parsing .minimax/hooks.json"},
		{"trailing junk", "{}\njunk", "parsing .minimax/hooks.json"},
		{"trailing closing brace", `{"hooks":{}}}`, "parsing .minimax/hooks.json"},
		{"trailing closing bracket", `{}]`, "parsing .minimax/hooks.json"},
		{"root is an array", `[{"hooks":{}}]`, "the top level must be a JSON object"},
		{"root is a string", `"hooks"`, "the top level must be a JSON object"},
		{"hooks is an array", `{"hooks":[]}`, "hooks must be an object"},
		{"hooks is null", `{"hooks":null}`, "hooks must be an object"},
		{"SessionStart is an object", `{"hooks":{"SessionStart":{}}}`, "hooks.SessionStart must be an array"},
		{"SessionStart is null", `{"hooks":{"SessionStart":null}}`, "hooks.SessionStart must be an array"},
		{"SessionStart is a string", `{"hooks":{"SessionStart":"x"}}`, "hooks.SessionStart must be an array"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDisk(t, dir, MCodeConfig, tt.content)
			before := readDisk(t, dir, MCodeConfig)

			if _, err := RegisterHook(dir, PlatformMCode); err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("RegisterHook = %v, want an error containing %q", err, tt.wantErr)
			}
			if _, err := HookRegistered(dir, PlatformMCode); err == nil || !strings.Contains(err.Error(), MCodeConfig) {
				t.Errorf("HookRegistered = %v, want an error naming the file", err)
			}
			if _, err := UnregisterHook(dir, PlatformMCode); err == nil || !strings.Contains(err.Error(), MCodeConfig) {
				t.Errorf("UnregisterHook = %v, want an error naming the file", err)
			}
			if after := readDisk(t, dir, MCodeConfig); after != before {
				t.Errorf("an invalid .minimax/hooks.json was rewritten:\n%s", after)
			}
		})
	}
}

// installedMCode is a project init'ed for mcode with the asset set Update
// needs.
func installedMCode(t *testing.T) (dir string, files []File) {
	t.Helper()
	isolateMCodeData(t)
	dir = t.TempDir()
	if _, err := Init(dir, "v1", []Platform{PlatformMCode}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	files, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	return dir, files
}

// TestInitRegistersHookMCode covers init's MCode side: the project file is
// written with the one group and no switch, the manifest records mcode under
// both platforms and hooks, and the other platforms' configs are not touched.
func TestInitRegistersHookMCode(t *testing.T) {
	t.Run("fresh project", func(t *testing.T) {
		isolateMCodeData(t)
		dir := t.TempDir()
		res, err := Init(dir, "vtest", []Platform{PlatformMCode})
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		if got := readDisk(t, dir, MCodeConfig); got != wantMCodeFile {
			t.Errorf(".minimax/hooks.json =\n%s\nwant\n%s", got, wantMCodeFile)
		}
		for _, rel := range []string{ClaudeConfig, ZCodeConfig} {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); !os.IsNotExist(err) {
				t.Errorf("init with mcode created %s, stat err = %v", rel, err)
			}
		}
		m := loadManifest(t, dir)
		if !reflect.DeepEqual(m.Platforms, []string{"mcode"}) || !reflect.DeepEqual(m.Hooks, []string{"mcode"}) {
			t.Errorf("manifest platforms/hooks = %v/%v, want [mcode]/[mcode]", m.Platforms, m.Hooks)
		}
		if !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformMCode}) || res.HookNotes != nil {
			t.Errorf("HooksAdded = %v, HookNotes = %v; want [mcode] and none", res.HooksAdded, res.HookNotes)
		}
	})

	t.Run("all platforms: three configs, hooks in canonical order", func(t *testing.T) {
		isolateMCodeData(t)
		dir := t.TempDir()
		res, err := Init(dir, "vtest", AllPlatforms)
		if err != nil {
			t.Fatalf("Init: %v", err)
		}
		for rel, want := range map[string]string{
			ClaudeConfig: wantClaudeFile,
			ZCodeConfig:  wantHookFile,
			MCodeConfig:  wantMCodeFile,
		} {
			if got := readDisk(t, dir, rel); got != want {
				t.Errorf("%s =\n%s\nwant\n%s", rel, got, want)
			}
		}
		m := loadManifest(t, dir)
		if !reflect.DeepEqual(m.Hooks, []string{"claude", "zcode", "mcode"}) {
			t.Errorf("manifest hooks = %v, want [claude zcode mcode]", m.Hooks)
		}
		if !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformClaude, PlatformZCode, PlatformMCode}) || res.HookNotes != nil {
			t.Errorf("HooksAdded = %v, HookNotes = %v; want [claude zcode mcode] and none", res.HooksAdded, res.HookNotes)
		}
	})
}

// TestInitInvalidMCodeConfigWritesNothing covers the order: a bad
// .minimax/hooks.json stops init before any asset, link, or manifest is
// written — even when other platforms would also register.
func TestInitInvalidMCodeConfigWritesNothing(t *testing.T) {
	isolateMCodeData(t)
	dir := t.TempDir()
	writeDisk(t, dir, MCodeConfig, "not json")
	before := snapshotTree(t, dir)

	_, err := Init(dir, "vtest", AllPlatforms)
	if err == nil || !strings.Contains(err.Error(), MCodeConfig) {
		t.Fatalf("Init = %v, want an error naming .minimax/hooks.json", err)
	}
	if after := snapshotTree(t, dir); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused init changed the tree:\nbefore %v\nafter  %v", before, after)
	}
}

// TestUpdateHookMCodeLifecycle covers MCode's side of update: a clean pass is
// idempotent, a hand-removed entry is a conflict until --force puts it back
// without a note, and deselecting mcode takes the entry back out and clears
// the manifest's hooks record.
func TestUpdateHookMCodeLifecycle(t *testing.T) {
	t.Run("clean pass is idempotent", func(t *testing.T) {
		dir, files := installedMCode(t)
		before := readDisk(t, dir, MCodeConfig)
		res, err := runUpdate(t, dir, files, false)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.HooksAdded != nil || res.HookNotes != nil || res.Conflicts != nil {
			t.Errorf("Update = %+v, want no hook change, note, or conflict", res)
		}
		if got := readDisk(t, dir, MCodeConfig); got != before {
			t.Errorf(".minimax/hooks.json changed:\n%s", got)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"mcode"}) {
			t.Errorf("manifest hooks = %v, want [mcode]", m.Hooks)
		}
	})

	t.Run("removed by hand: conflict, then force", func(t *testing.T) {
		dir, files := installedMCode(t)
		const removed = `{"hooks":{"SessionStart":[]}}`
		writeDisk(t, dir, MCodeConfig, removed)
		for _, attempt := range []string{"first", "rerun"} {
			res, err := runUpdate(t, dir, files, false)
			if err != nil {
				t.Fatalf("%s Update: %v", attempt, err)
			}
			if !reflect.DeepEqual(res.Conflicts, []string{MCodeConfig}) || res.HooksAdded != nil || res.HookNotes != nil {
				t.Errorf("%s Update = %+v, want the conflict and nothing added", attempt, res)
			}
			if got := readDisk(t, dir, MCodeConfig); got != removed {
				t.Errorf("%s: the deleted entry was put back without --force:\n%s", attempt, got)
			}
			if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"mcode"}) {
				t.Errorf("%s: manifest hooks = %v, want [mcode] kept", attempt, m.Hooks)
			}
		}
		res, err := runUpdate(t, dir, files, true)
		if err != nil {
			t.Fatalf("Update --force: %v", err)
		}
		if res.Conflicts != nil || !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformMCode}) || res.HookNotes != nil {
			t.Errorf("forced Update = %+v, want no conflict, the hook added, and no notes", res)
		}
		if got := readDisk(t, dir, MCodeConfig); got != wantMCodeFile {
			t.Errorf(".minimax/hooks.json after --force =\n%s\nwant\n%s", got, wantMCodeFile)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"mcode"}) {
			t.Errorf("manifest hooks = %v, want [mcode]", m.Hooks)
		}
	})

	t.Run("adopted from an old manifest", func(t *testing.T) {
		dir, files := installedMCode(t)
		writePlatformBaseline(t, dir, sha256Hex([]byte(HarnessBlock())), []string{"mcode"}, files)
		before := readDisk(t, dir, MCodeConfig)
		res, err := runUpdate(t, dir, files, false)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.HooksAdded != nil || res.HookNotes != nil || res.Conflicts != nil {
			t.Errorf("Update = %+v, want no hook change, note, or conflict", res)
		}
		if got := readDisk(t, dir, MCodeConfig); got != before {
			t.Errorf(".minimax/hooks.json changed:\n%s", got)
		}
		if m := loadManifest(t, dir); !reflect.DeepEqual(m.Hooks, []string{"mcode"}) {
			t.Errorf("manifest hooks = %v, want [mcode] adopted", m.Hooks)
		}
	})

	t.Run("deselected: the entry goes and the record clears", func(t *testing.T) {
		dir, files := installedMCode(t)
		const before = `{"enabled":false,"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"echo mine"}]},{"hooks":[{"type":"command","command":"bonsai hook session-start","timeout":10}]}],"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}]},"mcp":{"x":1}}`
		writeDisk(t, dir, MCodeConfig, before)
		res, err := runUpdate(t, dir, files, false, PlatformClaude)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if res.Conflicts != nil || res.HookNotes != nil || !reflect.DeepEqual(res.HooksAdded, []Platform{PlatformClaude}) {
			t.Errorf("Update = %+v, want claude added and no conflict or notes", res)
		}
		after := readDisk(t, dir, MCodeConfig)
		root := decodeHookConfig(t, after)
		wantGroups := decodeJSON(t, `[{"hooks":[{"type":"command","command":"echo mine"}]}]`)
		if !reflect.DeepEqual(sessionStartOfMCode(root), wantGroups) {
			t.Errorf("SessionStart groups = %v, want %v", sessionStartOfMCode(root), wantGroups)
		}
		if !reflect.DeepEqual(object(root, "hooks")["Stop"], decodeJSON(t, `[{"hooks":[{"type":"command","command":"echo stop"}]}]`)) {
			t.Errorf("the Stop event changed:\n%s", after)
		}
		if root["enabled"] != false || !reflect.DeepEqual(root["mcp"], decodeHookConfig(t, `{"x":1}`)) {
			t.Errorf(".minimax/hooks.json =\n%s\nwant the top-level enabled and mcp kept", after)
		}
		if got := readDisk(t, dir, ClaudeConfig); got != wantClaudeFile {
			t.Errorf(".claude/settings.json =\n%s\nwant\n%s", got, wantClaudeFile)
		}
		m := loadManifest(t, dir)
		if !reflect.DeepEqual(m.Hooks, []string{"claude"}) || !reflect.DeepEqual(m.Platforms, []string{"claude"}) {
			t.Errorf("manifest hooks/platforms = %v/%v, want [claude]/[claude]", m.Hooks, m.Platforms)
		}
	})
}

// TestUpdateHookMCodeInvalidWritesNothing covers the order on update for
// MCode: a bad .minimax/hooks.json errors before the first write, so no asset
// or other config changes and the manifest keeps its version.
func TestUpdateHookMCodeInvalidWritesNothing(t *testing.T) {
	for _, tt := range []struct {
		name      string
		platforms []Platform
	}{
		{"mcode selected", nil},
		{"mcode recorded but dropped", []Platform{PlatformClaude}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			isolateMCodeData(t)
			dir := t.TempDir()
			if _, err := Init(dir, "v1", []Platform{PlatformClaude, PlatformMCode}); err != nil {
				t.Fatalf("Init: %v", err)
			}
			files, err := Manifest()
			if err != nil {
				t.Fatal(err)
			}
			const edited = "local edit\n"
			editedPath := ".agents/skills/bonsai-code/SKILL.md"
			writeDisk(t, dir, editedPath, edited)
			writeDisk(t, dir, MCodeConfig, `{"hooks":[]}`)
			claudeBefore := readDisk(t, dir, ClaudeConfig)
			before := snapshotTree(t, dir)

			_, err = runUpdate(t, dir, files, true, tt.platforms...)
			if err == nil || !strings.Contains(err.Error(), MCodeConfig) {
				t.Fatalf("Update --force = %v, want an error naming .minimax/hooks.json", err)
			}
			if got := readDisk(t, dir, editedPath); got != edited {
				t.Errorf("the modified asset was overwritten: %q", got)
			}
			if after := snapshotTree(t, dir); !reflect.DeepEqual(before, after) {
				t.Errorf("a refused update changed the tree:\nbefore %v\nafter  %v", before, after)
			}
			if got := readDisk(t, dir, ClaudeConfig); got != claudeBefore {
				t.Errorf(".claude/settings.json = %q, want it untouched", got)
			}
			if m := loadManifest(t, dir); m.Version != "v1" {
				t.Errorf("manifest version = %q, want v1", m.Version)
			}
		})
	}
}
