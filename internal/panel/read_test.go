package panel

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

// extensions/openchamber/test/state.test.mjs's cases, ported one for one: the
// pure rules, over in-memory records and tasks, with the reads counted so a
// test can tell what was never looked at.

// fixture is records by file name and tasks by directory, with the reads
// recorded.
type fixture struct {
	reads struct {
		records []string
		tasks   []string
	}
	records map[string]string
	tasks   map[string]*parsedTask
}

func newFixture(records map[string]string, tasks map[string]*parsedTask) *fixture {
	return &fixture{records: records, tasks: tasks}
}

func (f *fixture) readRecord(name string) (string, bool) {
	f.reads.records = append(f.reads.records, name)
	text, has := f.records[name]
	return text, has
}

func (f *fixture) readTask(dir string) *parsedTask {
	f.reads.tasks = append(f.reads.tasks, dir)
	return f.tasks[dir]
}

func parseTaskFixture(t *testing.T, text string) *parsedTask {
	t.Helper()
	parsed, ok := parseTask(text)
	if !ok {
		t.Fatalf("parseTask(%s) = not a task", text)
	}
	return &parsed
}

func TestValidSessionID(t *testing.T) {
	if !validSessionID("ses_abc-123") || !validSessionID(many('a', 128)) {
		t.Error("well-formed ids should pass")
	}
	for _, bad := range []string{"", many('a', 129), "ses abc", "ses/abc", "ses.abc", "ses:abc", "sesé", "a\nb"} {
		if validSessionID(bad) {
			t.Errorf("validSessionID(%q) = true, want false", bad)
		}
	}
}

func TestBindingNames(t *testing.T) {
	want := []string{
		"opencode-ses_1.json",
		"ses_1.json",
		"zcode-ses_1.json",
		"claude-ses_1.json",
		"mcode-ses_1.json",
		"workbuddy-ses_1.json",
	}
	got := bindingNames("ses_1")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("bindingNames = %v, want %v", got, want)
	}
}

func TestPlatforms(t *testing.T) {
	want := []platform{
		{"claude", "Claude Code"},
		{"opencode", "OpenCode"},
		{"zcode", "ZCode"},
		{"mcode", "MCode"},
		{"workbuddy", "WorkBuddy"},
		{"unknown", "Unknown"},
	}
	if !reflect.DeepEqual(platforms, want) {
		t.Errorf("platforms = %v, want %v", platforms, want)
	}
}

func TestParseRecordName(t *testing.T) {
	for _, tc := range [][3]string{
		{"claude-cl-1.json", "claude", "cl-1"},
		{"opencode-ses_abc-123.json", "opencode", "ses_abc-123"},
		{"zcode-z-9.json", "zcode", "z-9"},
		{"mcode-m-1.json", "mcode", "m-1"},
		{"workbuddy-wb_2.json", "workbuddy", "wb_2"},
		{"ses_plain.json", "unknown", "ses_plain"},
		{"abc-def.json", "unknown", "abc-def"},
		{"zcode-sess_x.json", "zcode", "sess_x"},
		{"claude-x.json", "claude", "x"},
		{"claudex.json", "unknown", "claudex"},
		{"claude-.json", "unknown", "claude-"},
		{"workbuddy-.json", "unknown", "workbuddy-"},
	} {
		plat, id, ok := parseRecordName(tc[0])
		if !ok || plat != tc[1] || id != tc[2] {
			t.Errorf("parseRecordName(%q) = %q, %q, %v; want %q, %q, true", tc[0], plat, id, ok, tc[1], tc[2])
		}
	}
	if _, _, ok := parseRecordName("mcode-" + many('a', 129) + ".json"); ok {
		t.Error("an overlong remainder is not a record name")
	}
	for _, bad := range []string{
		".json",
		"ses_plain.txt",
		"ses_plain.json.bak",
		"ses space.json",
		"ses.abc.json",
		"ses/slash.json",
		many('a', 129) + ".json",
		"claude-a b.json",
		"",
		"..json",
	} {
		if _, _, ok := parseRecordName(bad); ok {
			t.Errorf("parseRecordName(%q) = ok, want not a record name", bad)
		}
	}
}

func TestPlainTaskDir(t *testing.T) {
	for _, ok := range []string{"12-27-demo", "a", "archive-2026", "my task", "é"} {
		if !plainTaskDir(ok) {
			t.Errorf("plainTaskDir(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"", ".", "..", "archive", "a/b", `a\b`, "a\x00b", "/a"} {
		if plainTaskDir(bad) {
			t.Errorf("plainTaskDir(%q) = true, want false", bad)
		}
	}
}

func TestParseRecord(t *testing.T) {
	if dir, ok := parseRecord("{\"task\": \"12-27-demo\"}\n"); !ok || dir != "12-27-demo" {
		t.Errorf(`parseRecord of a plain record = %q, %v; want 12-27-demo`, dir, ok)
	}
	if dir, ok := parseRecord(`{"task":"a","other":1}`); !ok || dir != "a" {
		t.Errorf("parseRecord with an extra field = %q, %v; want a", dir, ok)
	}
	for _, bad := range []string{"{not json", "", "null", "[]", `"x"`, "7", "{}", `{"task": 7}`, `{"task": null}`, `{"task": {"a":1}}`} {
		if _, ok := parseRecord(bad); ok {
			t.Errorf("parseRecord(%q) = ok, want not a record", bad)
		}
	}
}

func TestParseTask(t *testing.T) {
	full, ok := parseTask(`{"status":"coding","title":"Demo","base":"0123456789abcdef0123","branch":"demo","worktree":"../demo-wt","finishedAt":"2026-12-27T10:00:00Z","extra":"ignored"}`)
	if !ok {
		t.Fatal("a full task.json should parse")
	}
	want := parsedTask{status: "coding", title: "Demo", base: "0123456789abcdef0123", branch: "demo", worktree: "../demo-wt", finishedAt: "2026-12-27T10:00:00Z", statusKnown: true}
	if full != want {
		t.Errorf("full task = %+v, want %+v", full, want)
	}

	planning, ok := parseTask(`{"status":"planning","title":"P"}`)
	if !ok {
		t.Fatal("a minimal task.json should parse")
	}
	wantMinimal := parsedTask{status: "planning", title: "P", statusKnown: true}
	if planning != wantMinimal {
		t.Errorf("minimal task = %+v, want %+v", planning, wantMinimal)
	}

	nulled, ok := parseTask(`{"status":"reviewing","base":null}`)
	if !ok || nulled.base != "" || nulled.title != "" {
		t.Errorf("null fields should read as empty: %+v, %v", nulled, ok)
	}

	for _, tc := range []struct {
		text      string
		wantKnown bool
	}{
		{`{"status":"weird"}`, false},
		{`{"title":"no status"}`, false},
		{`{"status":""}`, false},
		{`{"status":"Finished"}`, false},
	} {
		got, ok := parseTask(tc.text)
		if !ok {
			t.Errorf("parseTask(%s) should parse", tc.text)
		}
		if got.statusKnown != tc.wantKnown {
			t.Errorf("parseTask(%s).statusKnown = %v, want %v", tc.text, got.statusKnown, tc.wantKnown)
		}
	}

	for _, bad := range []string{"{not json", "", "null", "[]", `"x"`, `{"status": 5}`, `{"title": ["a"]}`, `{"status":"coding","branch":{}}`} {
		if _, ok := parseTask(bad); ok {
			t.Errorf("parseTask(%q) = ok, want corrupted", bad)
		}
	}
}

func TestIsUnfinished(t *testing.T) {
	if isUnfinished(nil) {
		t.Error("no task is not unfinished")
	}
	if isUnfinished(&parsedTask{status: "finished"}) {
		t.Error("finished is not unfinished")
	}
	if !isUnfinished(&parsedTask{status: "planning"}) {
		t.Error("planning is unfinished")
	}
	if !isUnfinished(&parsedTask{status: "whatever"}) {
		t.Error("an unknown status is unfinished: the record decides, not the reader")
	}
}

func TestResolveBinding(t *testing.T) {
	demo := parseTaskFixture(t, `{"status":"coding","title":"Demo"}`)

	t.Run("no record at all is no binding, after every candidate", func(t *testing.T) {
		f := newFixture(nil, nil)
		if _, _, ok := resolve("ses_x", f.readRecord, f.readTask); ok {
			t.Error("no record should be no binding")
		}
		want := bindingNames("ses_x")
		if !reflect.DeepEqual(f.reads.records, want) {
			t.Errorf("records read = %v, want every candidate %v", f.reads.records, want)
		}
		if len(f.reads.tasks) != 0 {
			t.Errorf("tasks read = %v, want none", f.reads.tasks)
		}
	})

	t.Run("an invalid session id looks nothing up", func(t *testing.T) {
		for _, id := range []string{"", "ses x", "ses/../../etc"} {
			f := newFixture(map[string]string{"ses.json": `{"task":"demo"}`}, map[string]*parsedTask{"demo": demo})
			if _, _, ok := resolve(id, f.readRecord, f.readTask); ok {
				t.Errorf("resolve(%q) should not bind", id)
			}
			if len(f.reads.records) != 0 {
				t.Errorf("resolve(%q) read %v, want nothing", id, f.reads.records)
			}
		}
	})

	t.Run("opencode-<id>.json wins and the rest are never read", func(t *testing.T) {
		f := newFixture(map[string]string{
			"opencode-ses_a.json": `{"task":"demo"}`,
			"ses_a.json":          `{"task":"other"}`,
			"zcode-ses_a.json":    `{"task":"other"}`,
		}, map[string]*parsedTask{"demo": demo, "other": parseTaskFixture(t, `{"status":"planning"}`)})
		dir, _, ok := resolve("ses_a", f.readRecord, f.readTask)
		if !ok || dir != "demo" {
			t.Errorf("resolve = %q, %v; want demo", dir, ok)
		}
		if !reflect.DeepEqual(f.reads.records, []string{"opencode-ses_a.json"}) {
			t.Errorf("records read = %v, want only the first candidate", f.reads.records)
		}
	})

	t.Run("a record under a later candidate is found", func(t *testing.T) {
		bare := newFixture(map[string]string{"ses_b.json": `{"task":"demo"}`}, map[string]*parsedTask{"demo": demo})
		dir, _, ok := resolve("ses_b", bare.readRecord, bare.readTask)
		if !ok || dir != "demo" {
			t.Errorf("bare record = %q, %v; want demo", dir, ok)
		}
		want := []string{"opencode-ses_b.json", "ses_b.json"}
		if !reflect.DeepEqual(bare.reads.records, want) {
			t.Errorf("records read = %v, want %v", bare.reads.records, want)
		}

		zcode := newFixture(map[string]string{"zcode-ses_c.json": `{"task":"demo"}`, "claude-ses_c.json": `{"task":"other"}`}, map[string]*parsedTask{"demo": demo})
		dir, _, _ = resolve("ses_c", zcode.readRecord, zcode.readTask)
		if dir != "demo" {
			t.Errorf("zcode record = %q, want demo", dir)
		}

		mcode := newFixture(map[string]string{"mcode-ses_d.json": `{"task":"demo"}`}, map[string]*parsedTask{"demo": demo})
		resolve("ses_d", mcode.readRecord, mcode.readTask)
		wantM := []string{"opencode-ses_d.json", "ses_d.json", "zcode-ses_d.json", "claude-ses_d.json", "mcode-ses_d.json"}
		if !reflect.DeepEqual(mcode.reads.records, wantM) {
			t.Errorf("records read = %v, want %v", mcode.reads.records, wantM)
		}

		workbuddy := newFixture(map[string]string{"workbuddy-ses_w.json": `{"task":"demo"}`}, map[string]*parsedTask{"demo": demo})
		dir, _, _ = resolve("ses_w", workbuddy.readRecord, workbuddy.readTask)
		if dir != "demo" {
			t.Errorf("workbuddy record = %q, want demo", dir)
		}
		if !reflect.DeepEqual(workbuddy.reads.records, bindingNames("ses_w")) {
			t.Errorf("records read = %v, want every candidate", workbuddy.reads.records)
		}
	})

	t.Run("a broken first record is no binding and hides what lies behind it", func(t *testing.T) {
		f := newFixture(map[string]string{"opencode-ses_e.json": "{not json", "ses_e.json": `{"task":"demo"}`}, map[string]*parsedTask{"demo": demo})
		if _, _, ok := resolve("ses_e", f.readRecord, f.readTask); ok {
			t.Error("a broken first record should not bind")
		}
		if !reflect.DeepEqual(f.reads.records, []string{"opencode-ses_e.json"}) {
			t.Errorf("records read = %v, want only the broken one", f.reads.records)
		}
		if len(f.reads.tasks) != 0 {
			t.Errorf("tasks read = %v, want none", f.reads.tasks)
		}

		noTask := newFixture(map[string]string{"opencode-ses_f.json": "{}", "ses_f.json": `{"task":"demo"}`}, map[string]*parsedTask{"demo": demo})
		if _, _, ok := resolve("ses_f", noTask.readRecord, noTask.readTask); ok {
			t.Error("a record without a task should not bind")
		}
		if !reflect.DeepEqual(noTask.reads.records, []string{"opencode-ses_f.json"}) {
			t.Errorf("records read = %v, want only the empty one", noTask.reads.records)
		}
	})

	t.Run("a record naming no task directory is not followed", func(t *testing.T) {
		for _, taskDir := range []string{"", ".", "..", "archive", "../demo", "sub/demo", `a\b`} {
			record, err := json.Marshal(map[string]string{"task": taskDir})
			if err != nil {
				t.Fatal(err)
			}
			f := newFixture(map[string]string{"opencode-ses_g.json": string(record)}, map[string]*parsedTask{"demo": demo})
			_, _, ok := resolve("ses_g", f.readRecord, f.readTask)
			if ok {
				t.Errorf("task %q should not be followed", taskDir)
			}
			if len(f.reads.tasks) != 0 {
				t.Errorf("task %q: tasks read = %v, want none", taskDir, f.reads.tasks)
			}
		}
	})

	t.Run("a missing, broken, or finished task is a stale binding", func(t *testing.T) {
		missing := newFixture(map[string]string{"opencode-ses_h.json": `{"task":"gone"}`}, nil)
		if _, _, ok := resolve("ses_h", missing.readRecord, missing.readTask); ok {
			t.Error("a missing task should not bind")
		}

		broken := newFixture(map[string]string{"opencode-ses_h.json": `{"task":"broken"}`}, map[string]*parsedTask{"broken": nil})
		if _, _, ok := resolve("ses_h", broken.readRecord, broken.readTask); ok {
			t.Error("a broken task should not bind")
		}

		finished := newFixture(map[string]string{"opencode-ses_h.json": `{"task":"done"}`},
			map[string]*parsedTask{"done": parseTaskFixture(t, `{"status":"finished"}`)})
		if _, _, ok := resolve("ses_h", finished.readRecord, finished.readTask); ok {
			t.Error("a finished task should not bind")
		}
		if !reflect.DeepEqual(finished.reads.tasks, []string{"done"}) {
			t.Errorf("tasks read = %v, want [done]", finished.reads.tasks)
		}
	})
}

func TestGroupBindings(t *testing.T) {
	demo := parseTaskFixture(t, `{"status":"coding","title":"Demo"}`)
	other := parseTaskFixture(t, `{"status":"planning"}`)

	t.Run("platforms in fixed order, sessions sorted by id, current marked", func(t *testing.T) {
		records := map[string]string{
			"opencode-op_b.json":  `{"task":"demo"}`,
			"opencode-op_a.json":  `{"task":"demo"}`,
			"claude-cl_a.json":    `{"task":"demo"}`,
			"zcode-z_a.json":      `{"task":"demo"}`,
			"mcode-m_a.json":      `{"task":"demo"}`,
			"workbuddy-w_a.json":  `{"task":"demo"}`,
			"plain-1.json":        `{"task":"demo"}`,
			"ses_plain.json":      `{"task":"demo"}`,
			"opencode-other.json": `{"task":"other"}`,
		}
		names := []string{"opencode-other.json", "ses_plain.json", "plain-1.json", "workbuddy-w_a.json", "mcode-m_a.json", "zcode-z_a.json", "claude-cl_a.json", "opencode-op_a.json", "opencode-op_b.json"}
		f := newFixture(records, map[string]*parsedTask{"demo": demo, "other": other})
		grouped := groupBindings(names, f.readRecord, f.readTask, "op_a")
		if got, want := len(grouped), 2; got != want {
			t.Fatalf("grouped tasks = %d, want %d", got, want)
		}
		wantDemo := []platformGroup{
			{Platform: "claude", Label: "Claude Code", Sessions: []sessionRef{{ID: "cl_a"}}},
			{Platform: "opencode", Label: "OpenCode", Sessions: []sessionRef{{ID: "op_a", Current: true}, {ID: "op_b"}}},
			{Platform: "zcode", Label: "ZCode", Sessions: []sessionRef{{ID: "z_a"}}},
			{Platform: "mcode", Label: "MCode", Sessions: []sessionRef{{ID: "m_a"}}},
			{Platform: "workbuddy", Label: "WorkBuddy", Sessions: []sessionRef{{ID: "w_a"}}},
			{Platform: "unknown", Label: "Unknown", Sessions: []sessionRef{{ID: "plain-1"}, {ID: "ses_plain"}}},
		}
		if got := grouped["demo"]; !reflect.DeepEqual(got, wantDemo) {
			t.Errorf("demo groups = %+v, want %+v", got, wantDemo)
		}
		wantOther := []platformGroup{
			{Platform: "opencode", Label: "OpenCode", Sessions: []sessionRef{{ID: "other"}}},
		}
		if got := grouped["other"]; !reflect.DeepEqual(got, wantOther) {
			t.Errorf("other groups = %+v, want %+v", got, wantOther)
		}
		// A session id that is not one of them marks nothing.
		for _, sessionID := range []string{"", "bad id"} {
			grouped = groupBindings(names, f.readRecord, f.readTask, sessionID)
			var opencode platformGroup
			for _, g := range grouped["demo"] {
				if g.Platform == "opencode" {
					opencode = g
				}
			}
			if opencode.Sessions[0].Current || opencode.Sessions[1].Current {
				t.Errorf("sessionID %q marked a current session", sessionID)
			}
		}
	})

	t.Run("the first readable candidate wins, once, with its own platform", func(t *testing.T) {
		priorityRecords := map[string]string{
			"opencode-ses_a.json":  `{"task":"demo"}`,
			"ses_a.json":           `{"task":"other"}`,
			"zcode-ses_a.json":     `{"task":"other"}`,
			"claude-ses_a.json":    `{"task":"other"}`,
			"mcode-ses_a.json":     `{"task":"other"}`,
			"workbuddy-ses_a.json": `{"task":"other"}`,
		}
		f := newFixture(priorityRecords, map[string]*parsedTask{"demo": demo, "other": other})
		names := []string{"workbuddy-ses_a.json", "mcode-ses_a.json", "claude-ses_a.json", "zcode-ses_a.json", "ses_a.json", "opencode-ses_a.json"}
		grouped := groupBindings(names, f.readRecord, f.readTask, "")
		want := []platformGroup{
			{Platform: "opencode", Label: "OpenCode", Sessions: []sessionRef{{ID: "ses_a"}}},
		}
		if got := grouped["demo"]; !reflect.DeepEqual(got, want) {
			t.Errorf("demo groups = %+v, want %+v", got, want)
		}
		if _, has := grouped["other"]; has {
			t.Error("the record the first candidate hides should not bind")
		}
		if !reflect.DeepEqual(f.reads.records, []string{"opencode-ses_a.json"}) {
			t.Errorf("records read = %v, want only the winner", f.reads.records)
		}

		bare := newFixture(map[string]string{"ses_b.json": `{"task":"demo"}`, "zcode-ses_b.json": `{"task":"other"}`},
			map[string]*parsedTask{"demo": demo, "other": other})
		grouped = groupBindings([]string{"zcode-ses_b.json", "ses_b.json"}, bare.readRecord, bare.readTask, "")
		wantBare := []platformGroup{
			{Platform: "unknown", Label: "Unknown", Sessions: []sessionRef{{ID: "ses_b"}}},
		}
		if got := grouped["demo"]; !reflect.DeepEqual(got, wantBare) {
			t.Errorf("bare record groups = %+v, want %+v", got, wantBare)
		}
		wantReads := []string{"opencode-ses_b.json", "ses_b.json"}
		if !reflect.DeepEqual(bare.reads.records, wantReads) {
			t.Errorf("records read = %v, want %v", bare.reads.records, wantReads)
		}

		last := newFixture(map[string]string{
			"claude-ses_c.json":    `{"task":"demo"}`,
			"mcode-ses_c.json":     `{"task":"other"}`,
			"workbuddy-ses_w.json": `{"task":"demo"}`,
		}, map[string]*parsedTask{"demo": demo, "other": other})
		grouped = groupBindings([]string{"mcode-ses_c.json", "claude-ses_c.json", "workbuddy-ses_w.json"}, last.readRecord, last.readTask, "")
		wantLast := []platformGroup{
			{Platform: "claude", Label: "Claude Code", Sessions: []sessionRef{{ID: "ses_c"}}},
			{Platform: "workbuddy", Label: "WorkBuddy", Sessions: []sessionRef{{ID: "ses_w"}}},
		}
		if got := grouped["demo"]; !reflect.DeepEqual(got, wantLast) {
			t.Errorf("last-candidate groups = %+v, want %+v", got, wantLast)
		}
		if _, has := grouped["other"]; has {
			t.Error("the hidden candidate should not bind")
		}
		wantLastReads := []string{
			"opencode-ses_c.json",
			"ses_c.json",
			"zcode-ses_c.json",
			"claude-ses_c.json",
			"opencode-ses_w.json",
			"ses_w.json",
			"zcode-ses_w.json",
			"claude-ses_w.json",
			"mcode-ses_w.json",
			"workbuddy-ses_w.json",
		}
		if !reflect.DeepEqual(last.reads.records, wantLastReads) {
			t.Errorf("records read = %v, want %v", last.reads.records, wantLastReads)
		}
	})

	t.Run("a broken, stale, or finished first record hides the candidates behind it", func(t *testing.T) {
		scenarios := []struct {
			why   string
			text  string
			extra map[string]*parsedTask
		}{
			{"broken record", "{not json", nil},
			{"no plain task directory", `{"task":"../demo"}`, nil},
			{"missing task", `{"task":"gone"}`, map[string]*parsedTask{"gone": nil}},
			{"broken task", `{"task":"broken"}`, map[string]*parsedTask{"broken": nil}},
			{"finished task", `{"task":"done"}`, map[string]*parsedTask{"done": parseTaskFixture(t, `{"status":"finished"}`)}},
		}
		for _, sc := range scenarios {
			f := newFixture(map[string]string{"opencode-ses_x.json": sc.text, "ses_x.json": `{"task":"demo"}`},
				mergeTasks(t, map[string]*parsedTask{"demo": demo}, sc.extra))
			grouped := groupBindings([]string{"opencode-ses_x.json", "ses_x.json"}, f.readRecord, f.readTask, "")
			if len(grouped) != 0 {
				t.Errorf("%s: grouped = %v, want none", sc.why, grouped)
			}
			if !reflect.DeepEqual(f.reads.records, []string{"opencode-ses_x.json"}) {
				t.Errorf("%s: records read = %v, want only the first", sc.why, f.reads.records)
			}
		}
	})

	t.Run("no record means no entry, and non-record names are not read", func(t *testing.T) {
		f := newFixture(map[string]string{"opencode-ses_a.json": `{"task":"demo"}`}, map[string]*parsedTask{"demo": demo, "other": other})
		if grouped := groupBindings(nil, f.readRecord, f.readTask, "ses_a"); len(grouped) != 0 {
			t.Errorf("grouped = %v, want none", grouped)
		}
		if len(f.reads.records) != 0 {
			t.Errorf("records read = %v, want none", f.reads.records)
		}
		grouped := groupBindings([]string{"notes.txt", ".json", "ses.a.json", "opencode-ses_a.json"}, f.readRecord, f.readTask, "ses_a")
		if len(grouped) != 1 {
			t.Fatalf("grouped tasks = %d, want 1", len(grouped))
		}
		want := []platformGroup{
			{Platform: "opencode", Label: "OpenCode", Sessions: []sessionRef{{ID: "ses_a", Current: true}}},
		}
		if got := grouped["demo"]; !reflect.DeepEqual(got, want) {
			t.Errorf("demo groups = %+v, want %+v", got, want)
		}
	})
}

func mergeTasks(t *testing.T, base, extra map[string]*parsedTask) map[string]*parsedTask {
	t.Helper()
	merged := map[string]*parsedTask{}
	for dir, task := range base {
		merged[dir] = task
	}
	for dir, task := range extra {
		merged[dir] = task
	}
	return merged
}

func TestStageTrack(t *testing.T) {
	track := func(status string) []string {
		var out []string
		for _, stage := range stageTrack(status) {
			out = append(out, stage.Name+":"+stage.State)
		}
		return out
	}
	for _, tc := range []struct {
		status string
		want   []string
	}{
		{"planning", []string{"planning:current", "coding:future", "reviewing:future", "finishing:future", "finished:future"}},
		{"coding", []string{"planning:passed", "coding:current", "reviewing:future", "finishing:future", "finished:future"}},
		{"reviewing", []string{"planning:passed", "coding:passed", "reviewing:current", "finishing:future", "finished:future"}},
		{"finishing", []string{"planning:passed", "coding:passed", "reviewing:passed", "finishing:current", "finished:future"}},
		{"finished", []string{"planning:passed", "coding:passed", "reviewing:passed", "finishing:passed", "finished:current"}},
	} {
		if got := track(tc.status); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("stageTrack(%s) = %v, want %v", tc.status, got, tc.want)
		}
	}
	for _, unknown := range []string{"", "done", "Finished", "planning "} {
		if stageTrack(unknown) != nil {
			t.Errorf("stageTrack(%q) = a track, want none", unknown)
		}
	}
}

func TestListArtifacts(t *testing.T) {
	existing := func(names ...string) func(string) bool {
		return func(name string) bool { return slices.Contains(names, name) }
	}
	got := listArtifacts("12-27-demo", existing("prd.md", "design.md", "implement.md"))
	want := []docRef{
		{Name: "prd.md", Path: ".bonsai/tasks/12-27-demo/prd.md"},
		{Name: "design.md", Path: ".bonsai/tasks/12-27-demo/design.md"},
		{Name: "implement.md", Path: ".bonsai/tasks/12-27-demo/implement.md"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("listArtifacts = %+v, want %+v", got, want)
	}
	if got := namesOf(listArtifacts("12-27-demo", existing("implement.md", "prd.md"))); !reflect.DeepEqual(got, []string{"prd.md", "implement.md"}) {
		t.Errorf("partial artifacts order = %v, want prd.md then implement.md", got)
	}
	if got := namesOf(listArtifacts("12-27-demo", existing("design.md"))); !reflect.DeepEqual(got, []string{"design.md"}) {
		t.Errorf("single artifact = %v, want design.md", got)
	}
	if got := listArtifacts("12-27-demo", existing()); len(got) != 0 {
		t.Errorf("no artifacts = %+v, want an empty list", got)
	}
	if artifactPath("12-27-demo", "prd.md") != ".bonsai/tasks/12-27-demo/prd.md" {
		t.Errorf("artifactPath = %s", artifactPath("12-27-demo", "prd.md"))
	}
}

func TestShortBase(t *testing.T) {
	for _, tc := range [][2]string{
		{"0123456789abcdef0123", "0123456"},
		{"abc", "abc"},
		{"", ""},
	} {
		if got := shortBase(tc[0]); got != tc[1] {
			t.Errorf("shortBase(%q) = %q, want %q", tc[0], got, tc[1])
		}
	}
}

func TestResolveWorktreePath(t *testing.T) {
	for _, tc := range [][3]string{
		{"/abs/project", "/abs/wt", "/abs/wt"},
		{"/abs/project", "/abs/../wt", "/abs/../wt"},
		{"/abs/project", "../bonsai-worktrees/12-27-demo", "/abs/bonsai-worktrees/12-27-demo"},
		{"/abs/project/", "./wt", "/abs/project/wt"},
		{"/abs/project", "a/../../wt", "/abs/wt"},
		{"/abs/project", "../../../wt", "/wt"},
		{"/abs/project", "", "/abs/project"},
		{`C:\project`, "../wt", `C:\wt`},
		{`C:\project`, `C:\elsewhere`, `C:\elsewhere`},
	} {
		if got := resolveWorktreePath(tc[0], tc[1]); got != tc[2] {
			t.Errorf("resolveWorktreePath(%q, %q) = %q, want %q", tc[0], tc[1], got, tc[2])
		}
	}
}

func namesOf(docs []docRef) []string {
	var out []string
	for _, d := range docs {
		out = append(out, d.Name)
	}
	return out
}

func many(c byte, n int) string {
	out := make([]byte, n)
	for i := range out {
		out[i] = c
	}
	return string(out)
}
