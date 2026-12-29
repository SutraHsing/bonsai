package task

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// sessionEnv is a getenv over a fixed table; a key outside it is unset.
func sessionEnv(env map[string]string) func(string) string {
	return func(key string) string { return env[key] }
}

// sessionPath is the path of a session record file under the store.
func sessionPath(s *Store, file string) string {
	return filepath.Join(s.sessionsDir(), file)
}

// writeSession writes a raw record file into the sessions directory.
func writeSession(t *testing.T, s *Store, file, content string) {
	t.Helper()
	if err := os.MkdirAll(s.sessionsDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sessionPath(s, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// readSession reads a record file back.
func readSession(t *testing.T, s *Store, file string) string {
	t.Helper()
	data, err := os.ReadFile(sessionPath(s, file))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// sessionExists reports whether the record file is on disk.
func sessionExists(s *Store, file string) bool {
	_, err := os.Lstat(sessionPath(s, file))
	return err == nil
}

func TestSessionIdentity(t *testing.T) {
	tests := []struct {
		name         string
		env          map[string]string
		wantID       string
		wantPlatform string
	}{
		{
			"nothing set",
			map[string]string{},
			"", "",
		},
		{
			"OpenCode",
			map[string]string{"OPENCODE": "1", "OPENCODE_SESSION_ID": "ses_a"},
			"ses_a", platformOpenCode,
		},
		{
			"nested: OPENCODE wins over CLAUDECODE, MCode's flags, and ZCode's id",
			map[string]string{
				"OPENCODE": "1", "OPENCODE_SESSION_ID": "ses_a",
				"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "sess_c",
				"MCODE_APP_SCHEME": "minimax-cn", "MINIMAX_HOOKS_DIR": "/tmp/p/.minimax", "MINIMAX_PROJECT_DIR": "/tmp/p",
				"ZCODE_SESSION_ID": "sess_z", "CLAUDE_SESSION_ID": "sess_z",
			},
			"ses_a", platformOpenCode,
		},
		{
			"empty OPENCODE counts as unset",
			map[string]string{"OPENCODE": "", "OPENCODE_SESSION_ID": "ses_a", "ZCODE_SESSION_ID": "sess_z"},
			"sess_z", platformZCode,
		},
		{
			"OPENCODE with no id voids the source, falling back to no harness",
			map[string]string{
				"OPENCODE": "1", "OPENCODE_SESSION_ID": "",
				"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "sess_c", "ZCODE_SESSION_ID": "sess_z",
			},
			"", "",
		},
		{
			"invalid OpenCode id voids the source, platform included",
			map[string]string{"OPENCODE": "1", "OPENCODE_SESSION_ID": "../x", "ZCODE_SESSION_ID": "sess_z"},
			"", "",
		},
		{
			"ZCode",
			map[string]string{"ZCODE_SESSION_ID": "sess_z", "CLAUDE_SESSION_ID": "sess_z"},
			"sess_z", platformZCode,
		},
		{
			"only CLAUDE_SESSION_ID: no prefix",
			map[string]string{"CLAUDE_SESSION_ID": "sess_c"},
			"sess_c", "",
		},
		{
			"nested: CLAUDECODE wins over ZCode's variables",
			map[string]string{
				"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "sess_c",
				"ZCODE_SESSION_ID": "sess_z", "CLAUDE_SESSION_ID": "sess_z",
			},
			"sess_c", platformClaude,
		},
		{
			"empty strings count as unset",
			map[string]string{"CLAUDECODE": "", "CLAUDE_CODE_SESSION_ID": "sess_c", "ZCODE_SESSION_ID": "", "CLAUDE_SESSION_ID": "sess_c"},
			"sess_c", "",
		},
		{
			"MCode via MCODE_APP_SCHEME: no id",
			map[string]string{"MCODE_APP_SCHEME": "minimax-cn"},
			"", PlatformMCode,
		},
		{
			"MCode via MINIMAX_HOOKS_DIR: no id",
			map[string]string{"MINIMAX_HOOKS_DIR": "/tmp/p/.minimax"},
			"", PlatformMCode,
		},
		{
			"MCode via MINIMAX_PROJECT_DIR: no id",
			map[string]string{"MINIMAX_PROJECT_DIR": "/tmp/p"},
			"", PlatformMCode,
		},
		{
			"nested: CLAUDECODE wins over MCode's flags",
			map[string]string{
				"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "sess_c",
				"MCODE_APP_SCHEME": "minimax-cn", "MINIMAX_HOOKS_DIR": "/tmp/p/.minimax", "MINIMAX_PROJECT_DIR": "/tmp/p",
			},
			"sess_c", platformClaude,
		},
		{
			"nested: MCode wins over ZCode's session id",
			map[string]string{
				"MCODE_APP_SCHEME": "minimax-cn", "MINIMAX_PROJECT_DIR": "/tmp/p",
				"ZCODE_SESSION_ID": "sess_z", "CLAUDE_SESSION_ID": "sess_z",
			},
			"", PlatformMCode,
		},
		{
			"empty MCode flags count as unset",
			map[string]string{
				"MCODE_APP_SCHEME": "", "MINIMAX_HOOKS_DIR": "", "MINIMAX_PROJECT_DIR": "",
				"ZCODE_SESSION_ID": "sess_z",
			},
			"sess_z", platformZCode,
		},
		{
			"CLAUDECODE with no id voids the source",
			map[string]string{"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "", "ZCODE_SESSION_ID": "sess_z"},
			"", "",
		},
		{
			"invalid Claude Code id voids the source, platform included",
			map[string]string{"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "../x", "ZCODE_SESSION_ID": "sess_z"},
			"", "",
		},
		{
			"invalid ZCode id voids the source",
			map[string]string{"ZCODE_SESSION_ID": "sess/z", "CLAUDE_SESSION_ID": "sess_c"},
			"", "",
		},
		{
			"invalid unprefixed id voids the source",
			map[string]string{"CLAUDE_SESSION_ID": "sess c"},
			"", "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, platform := SessionIdentity(sessionEnv(tt.env))
			if id != tt.wantID || platform != tt.wantPlatform {
				t.Errorf("SessionIdentity = %q, %q; want %q, %q", id, platform, tt.wantID, tt.wantPlatform)
			}
		})
	}
}

func TestSessionIDWhitelist(t *testing.T) {
	for _, id := range []string{"a", "sess_a", "0-9", "A_Z", "sess_9d9d4487-f107-4f78-924e-eddb6bc87404", strings.Repeat("a", 128)} {
		if !validSessionID(id) {
			t.Errorf("validSessionID(%q) = false, want true", id)
		}
	}
	for _, id := range []string{
		"", ".", "..", "../x", "/x", "x/", `x\`, "a.b", "a b", "a:b", "sé", "a\n",
		strings.Repeat("a", 129),
	} {
		if validSessionID(id) {
			t.Errorf("validSessionID(%q) = true, want false", id)
		}
	}
}

// TestPlainTaskDir pins what counts as a task directory name: one path
// element on this system, and not the archive.
func TestPlainTaskDir(t *testing.T) {
	for _, name := range []string{"", ".", "..", "archive", "a/b", "../x", "archive/2026-11/11-01-old", "a\x00b", "\x00"} {
		if plainTaskDir(name) {
			t.Errorf("plainTaskDir(%q) = true, want false", name)
		}
	}
	for _, name := range []string{"12-20-demo", "12-20-archive", "archive-2026", "a.b", "a b", ".hidden", "..dots", "end..", "ü", "-", "a:b"} {
		if !plainTaskDir(name) {
			t.Errorf("plainTaskDir(%q) = false, want true", name)
		}
	}
	// A backslash separates paths on some systems and names on the others;
	// either way the predicate agrees with the file system it runs on.
	if got, want := plainTaskDir(`a\b`), !os.IsPathSeparator('\\'); got != want {
		t.Errorf(`plainTaskDir("a\b") = %v, want %v`, got, want)
	}
}

// TestNewNamesArePlainTaskDirs holds the two definitions together: every
// directory name New can produce is a plain task directory name, so a record
// written for it is followed.
func TestNewNamesArePlainTaskDirs(t *testing.T) {
	s := newTestStore(t)
	for _, slug := range []string{"demo", "archive", "a.b", "..dots", ".hidden", "a b", "a-b_c", "ü", "-"} {
		name, err := s.New(slug, "a title")
		if err != nil {
			t.Fatalf("New(%q): %v", slug, err)
		}
		if !plainTaskDir(name) {
			t.Errorf("New(%q) made %q, which plainTaskDir rejects", slug, name)
		}
	}
}

// TestNewRejectsNonPortableSlugs covers slugs that cannot be a directory
// name on every supported system: task directories travel through git, and
// Windows drops a trailing dot or space and rejects the reserved characters.
func TestNewRejectsNonPortableSlugs(t *testing.T) {
	s := newTestStore(t)
	for _, slug := range []string{"end..", "trail ", "a:b", "a*b", "a?b", `a"b`, "a<b", "a>b", "a|b", "a\tb"} {
		if _, err := s.New(slug, "a title"); err == nil || !strings.Contains(err.Error(), "invalid task slug") {
			t.Errorf("New(%q) = %v, want an invalid task slug error", slug, err)
		}
	}
}

// TestResolveSession covers the source order and the prefix rule: the first
// valid id wins, an invalid source falls through to the next, and the
// environment's platform prefixes the record only for the environment's id.
func TestResolveSession(t *testing.T) {
	tests := []struct {
		name       string
		envID      string
		envPlat    string
		sources    []string
		wantID     string
		wantPrefix string
	}{
		{
			"first valid source wins, with no prefix of its own",
			"sess_env", platformZCode, []string{"sess_stdin", "sess_env", "sess_flag"},
			"sess_stdin", "",
		},
		{
			"invalid stdin falls through to the environment, keeping its platform",
			"sess_env", platformZCode, []string{"../x", "sess_env", "sess_flag"},
			"sess_env", platformZCode,
		},
		{
			"an empty source is no source",
			"sess_env", platformZCode, []string{"", "sess_env", ""},
			"sess_env", platformZCode,
		},
		{
			"a flag id over the environment: no prefix",
			"sess_env", platformZCode, []string{"sess_flag", "sess_env"},
			"sess_flag", "",
		},
		{
			"the environment without a platform",
			"sess_env", "", []string{"", "sess_env", ""},
			"sess_env", "",
		},
		{
			"no environment: the flag alone",
			"", "", []string{"", "", "sess_flag"},
			"sess_flag", "",
		},
		{
			"every source invalid is no session",
			"sess_env", platformZCode, []string{"../x", "", "a/b"},
			"", "",
		},
		{
			"no sources at all",
			"", "", nil,
			"", "",
		},
		{
			"mcode: a stdin id is always prefixed mcode",
			"", PlatformMCode, []string{"mvs_stdin", "", ""},
			"mvs_stdin", PlatformMCode,
		},
		{
			"mcode: a flag id is prefixed mcode",
			"", PlatformMCode, []string{"", "", "mvs_flag"},
			"mvs_flag", PlatformMCode,
		},
		{
			"mcode: even an id matching the environment's is prefixed mcode",
			"sess_env", PlatformMCode, []string{"", "sess_env", ""},
			"sess_env", PlatformMCode,
		},
		{
			"mcode: every source invalid is no session, no prefix",
			"", PlatformMCode, []string{"../x", "", "a/b"},
			"", "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, prefix := ResolveSession(tt.envID, tt.envPlat, tt.sources...)
			if id != tt.wantID || prefix != tt.wantPrefix {
				t.Errorf("ResolveSession = %q, %q; want %q, %q", id, prefix, tt.wantID, tt.wantPrefix)
			}
		})
	}
}

func TestHookSessionID(t *testing.T) {
	// The shape ZCode 4.2.1 hands a SessionStart hook (both spellings of the
	// id, camelCase alongside snake_case).
	zcodeInput := `{"cwd":"/tmp/p","hookEventName":"SessionStart","mode":"guarded","sessionId":"sess_z","source":"fork","hook_event_name":"SessionStart","session_id":"sess_z","transcript_path":"/tmp/t.jsonl","transcriptPath":"/tmp/t.jsonl"}`
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"snake_case id", `{"session_id":"sess_a","hook_event_name":"SessionStart"}`, "sess_a"},
		{"ZCode's input", zcodeInput, "sess_z"},
		{"an id the whitelist rejects still comes through", `{"session_id":"../x"}`, "../x"},
		{"no id", `{"hook_event_name":"SessionStart"}`, ""},
		{"only camelCase is not read", `{"sessionId":"sess_a"}`, ""},
		{"id not a string", `{"session_id":42}`, ""},
		{"empty input", "", ""},
		{"malformed", `{"session_id":`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HookSessionID(strings.NewReader(tt.in)); got != tt.want {
				t.Errorf("HookSessionID = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("unreadable reader", func(t *testing.T) {
		if got := HookSessionID(errReader{}); got != "" {
			t.Errorf("HookSessionID = %q, want empty", got)
		}
	})
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("closed") }

func TestBindWritesRecord(t *testing.T) {
	s := newTestStore(t)
	gitRoot(t, s.root)

	if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if got, want := readSession(t, s, "zcode-sess_a.json"), "{\n  \"task\": \"12-20-demo\"\n}\n"; got != want {
		t.Errorf("record = %q, want %q", got, want)
	}
	if data, err := os.ReadFile(filepath.Join(s.root, ".bonsai", ".runtime", ".gitignore")); err != nil || string(data) != "*\n" {
		t.Errorf(".bonsai/.runtime/.gitignore = %q (%v), want %q", data, err, "*\n")
	}

	// Rebinding replaces: one session, one task.
	if err := s.Bind("12-20-other", platformZCode, "sess_a"); err != nil {
		t.Fatalf("rebind: %v", err)
	}
	if got := readSession(t, s, "zcode-sess_a.json"); !strings.Contains(got, `"task": "12-20-other"`) {
		t.Errorf("record after rebind = %q, want the new task", got)
	}
	if files, _ := os.ReadDir(s.sessionsDir()); len(files) != 1 {
		t.Errorf("%d record files, want the one for the session", len(files))
	}

	// Another platform gets its own file, and no platform gets no prefix.
	for _, tc := range []struct{ prefix, id, file string }{
		{platformClaude, "sess_c", "claude-sess_c.json"},
		{PlatformMCode, "sess_m", "mcode-sess_m.json"},
		{"", "sess_b", "sess_b.json"},
	} {
		if err := s.Bind("12-20-demo", tc.prefix, tc.id); err != nil {
			t.Fatalf("Bind %q: %v", tc.file, err)
		}
		if !sessionExists(s, tc.file) {
			t.Errorf("%s missing", tc.file)
		}
	}

	if out := runGit(t, s.root, "status", "--porcelain"); strings.Contains(out, ".bonsai/.runtime") {
		t.Errorf("git status lists the runtime directory:\n%s", out)
	}
}

func TestBindRejectsInvalidID(t *testing.T) {
	s := newTestStore(t)
	for _, id := range []string{"", "../x", "a/b"} {
		err := s.Bind("12-20-demo", platformZCode, id)
		if err == nil || !strings.Contains(err.Error(), "invalid session id") {
			t.Errorf("Bind(%q) = %v, want an invalid session id error", id, err)
		}
	}
	if _, err := os.Stat(filepath.Join(s.root, ".bonsai", ".runtime")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused Bind created .bonsai/.runtime, stat err = %v", err)
	}
}

// TestLookupBindingNames covers the three names a record may have: the exact
// one for the platform, and the candidates that find it when bind and the
// reader disagree about the platform.
func TestLookupBindingNames(t *testing.T) {
	tests := []struct {
		name   string
		bind   string // prefix Bind wrote with
		lookup string // prefix LookupBinding is asked with
	}{
		{"exact, prefixed", platformZCode, platformZCode},
		{"exact, unprefixed", "", ""},
		{"unprefixed finds zcode's record", platformZCode, ""},
		{"zcode finds the unprefixed record", "", platformZCode},
		{"claude finds zcode's record", platformZCode, platformClaude},
		{"zcode finds claude's record", platformClaude, platformZCode},
		{"unprefixed finds claude's record", platformClaude, ""},
		{"unprefixed finds mcode's record", PlatformMCode, ""},
		{"mcode finds the unprefixed record", "", PlatformMCode},
		{"claude finds mcode's record", PlatformMCode, platformClaude},
		{"mcode finds claude's record", platformClaude, PlatformMCode},
		{"zcode finds mcode's record", PlatformMCode, platformZCode},
		{"mcode finds zcode's record", platformZCode, PlatformMCode},
		{"unprefixed finds opencode's record", platformOpenCode, ""},
		{"opencode finds the unprefixed record", "", platformOpenCode},
		{"opencode finds zcode's record", platformZCode, platformOpenCode},
		{"zcode finds opencode's record", platformOpenCode, platformZCode},
		{"opencode finds claude's record", platformClaude, platformOpenCode},
		{"claude finds opencode's record", platformOpenCode, platformClaude},
		{"opencode finds mcode's record", PlatformMCode, platformOpenCode},
		{"mcode finds opencode's record", platformOpenCode, PlatformMCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			addTask(t, s, "12-20-demo", StatusCoding, nil)
			if err := s.Bind("12-20-demo", tt.bind, "sess_a"); err != nil {
				t.Fatalf("Bind: %v", err)
			}
			got, err := s.LookupBinding(tt.lookup, "sess_a")
			if err != nil || got != "12-20-demo" {
				t.Errorf("LookupBinding = %q, %v; want 12-20-demo", got, err)
			}
		})
	}

	// The exact name is read first; a candidate behind it does not shadow it.
	t.Run("exact name is preferred over candidates", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-exact", StatusPlanning, nil)
		addTask(t, s, "12-20-candidate", StatusPlanning, nil)
		writeSession(t, s, "zcode-sess_a.json", "{\n  \"task\": \"12-20-exact\"\n}\n")
		writeSession(t, s, "sess_a.json", "{\n  \"task\": \"12-20-candidate\"\n}\n")
		got, err := s.LookupBinding(platformZCode, "sess_a")
		if err != nil || got != "12-20-exact" {
			t.Errorf("LookupBinding = %q, %v; want the exact record's 12-20-exact", got, err)
		}
	})

	// What List lists, Resolve resolves and Bind records, the lookup honors: a
	// backslash is part of a name wherever it is no path separator, so a
	// hand-made directory carrying one binds like any other.
	t.Run("a name holding a backslash, where it separates nothing", func(t *testing.T) {
		if os.IsPathSeparator('\\') {
			t.Skip("a backslash is a path separator on this system")
		}
		s := newTestStore(t)
		addTask(t, s, `12-20-we\ird`, StatusPlanning, nil)
		name, err := s.Resolve(`we\ird`) // what `bonsai task bind 'we\ird'` resolves to
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if err := s.Bind(name, platformZCode, "sess_a"); err != nil {
			t.Fatalf("Bind: %v", err)
		}
		got, err := s.LookupBinding(platformZCode, "sess_a")
		if err != nil || got != name {
			t.Errorf("LookupBinding = %q, %v; want %q, the task bind just recorded", got, err, name)
		}
		if !sessionExists(s, "zcode-sess_a.json") {
			t.Error("the record of a task the store lists was deleted")
		}
	})

	t.Run("no record", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusPlanning, nil)
		got, err := s.LookupBinding(platformZCode, "sess_a")
		if err != nil || got != "" {
			t.Errorf("LookupBinding = %q, %v; want no binding", got, err)
		}
	})

	t.Run("invalid id is no binding", func(t *testing.T) {
		s := newTestStore(t)
		got, err := s.LookupBinding(platformZCode, "../x")
		if err != nil || got != "" {
			t.Errorf("LookupBinding = %q, %v; want no binding", got, err)
		}
	})
}

// TestLookupBindingUnreadableExact pins the exact-name rule: a record under
// the exact name that fails to parse is no binding, stays on disk, and is not
// stepped over to a candidate.
func TestLookupBindingUnreadableExact(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "12-20-demo", StatusPlanning, nil)
	writeSession(t, s, "zcode-sess_a.json", "{not json")
	writeSession(t, s, "sess_a.json", "{\n  \"task\": \"12-20-demo\"\n}\n")

	got, err := s.LookupBinding(platformZCode, "sess_a")
	if err != nil || got != "" {
		t.Errorf("LookupBinding = %q, %v; want no binding", got, err)
	}
	if data := readSession(t, s, "zcode-sess_a.json"); data != "{not json" {
		t.Errorf("unreadable record = %q, want it left as written", data)
	}
}

// TestLookupBindingUnreadableExactMCode pins the exact-name rule for mcode:
// an mcode-<id>.json that fails to parse is no binding, stays on disk, and is
// not stepped over to the unprefixed candidate.
func TestLookupBindingUnreadableExactMCode(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "12-20-demo", StatusPlanning, nil)
	writeSession(t, s, "mcode-sess_a.json", "{not json")
	writeSession(t, s, "sess_a.json", "{\n  \"task\": \"12-20-demo\"\n}\n")

	got, err := s.LookupBinding(PlatformMCode, "sess_a")
	if err != nil || got != "" {
		t.Errorf("LookupBinding = %q, %v; want no binding", got, err)
	}
	if data := readSession(t, s, "mcode-sess_a.json"); data != "{not json" {
		t.Errorf("unreadable record = %q, want it left as written", data)
	}
}

// TestBindingNames pins the candidate order: the exact name first, then
// <id>.json, zcode-<id>.json, claude-<id>.json, mcode-<id>.json,
// opencode-<id>.json, skipping the one that is already the exact name.
func TestBindingNames(t *testing.T) {
	tests := []struct {
		prefix, id string
		want       []string
	}{
		{"", "s", []string{"s.json", "zcode-s.json", "claude-s.json", "mcode-s.json", "opencode-s.json"}},
		{platformZCode, "s", []string{"zcode-s.json", "s.json", "claude-s.json", "mcode-s.json", "opencode-s.json"}},
		{platformClaude, "s", []string{"claude-s.json", "s.json", "zcode-s.json", "mcode-s.json", "opencode-s.json"}},
		{PlatformMCode, "s", []string{"mcode-s.json", "s.json", "zcode-s.json", "claude-s.json", "opencode-s.json"}},
		{platformOpenCode, "s", []string{"opencode-s.json", "s.json", "zcode-s.json", "claude-s.json", "mcode-s.json"}},
	}
	for _, tt := range tests {
		if got := bindingNames(tt.prefix, tt.id); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("bindingNames(%q, %q) = %v, want %v", tt.prefix, tt.id, got, tt.want)
		}
	}
}

// TestLookupBindingStale covers the record's end of life: pointing at no task
// directory, or at a finished task, gets it deleted and reported as no
// binding; a task.json that will not parse leaves it alone, binding nothing.
func TestLookupBindingStale(t *testing.T) {
	tests := []struct {
		name      string
		status    string
		breakTask func(t *testing.T, s *Store) // nil = the task is intact
		bound     bool                         // the record still names a live task
		kept      bool                         // the record stays on disk
	}{
		{name: "finished task is unbound from", status: StatusFinished},
		{name: "unfinished task stays bound", status: StatusReviewing, bound: true, kept: true},
		{name: "task directory gone", status: StatusPlanning, breakTask: func(t *testing.T, s *Store) {
			if err := os.RemoveAll(s.dir("12-20-demo")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "task.json gone", status: StatusPlanning, breakTask: func(t *testing.T, s *Store) {
			if err := os.Remove(s.file("12-20-demo")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "task.json will not parse", status: StatusPlanning, kept: true, breakTask: func(t *testing.T, s *Store) {
			if err := os.WriteFile(s.file("12-20-demo"), []byte("{not json"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "record points into archive", status: StatusPlanning, breakTask: func(t *testing.T, s *Store) {
			addTask(t, s, filepath.Join("archive", "2026-11", "11-01-old"), StatusPlanning, nil)
			writeSession(t, s, "zcode-sess_a.json", "{\n  \"task\": \"archive/2026-11/11-01-old\"\n}\n")
		}},
		{name: "record escapes tasks directory", status: StatusPlanning, breakTask: func(t *testing.T, s *Store) {
			// A live task.json where ../outside resolves: a record that was
			// followed would bind to it.
			outside := filepath.Join(s.root, ".bonsai", "outside", "task.json")
			if err := os.MkdirAll(filepath.Dir(outside), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(outside, []byte("{\n  \"status\": \"planning\"\n}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			writeSession(t, s, "zcode-sess_a.json", "{\n  \"task\": \"../outside\"\n}\n")
		}},
		{name: "record's task name holds a NUL, which no file system lets name a directory", status: StatusPlanning, breakTask: func(t *testing.T, s *Store) {
			// The JSON escape, so the record parses and the NUL lands in the name.
			writeSession(t, s, "zcode-sess_a.json", "{\n  \"task\": \"12-20\\u0000demo\"\n}\n")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			addTask(t, s, "12-20-demo", tt.status, nil)
			if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
				t.Fatalf("Bind: %v", err)
			}
			if tt.breakTask != nil {
				tt.breakTask(t, s)
			}

			want := ""
			if tt.bound {
				want = "12-20-demo"
			}
			got, err := s.LookupBinding(platformZCode, "sess_a")
			if err != nil || got != want {
				t.Errorf("LookupBinding = %q, %v; want %q", got, err, want)
			}
			if exists := sessionExists(s, "zcode-sess_a.json"); exists != tt.kept {
				t.Errorf("record on disk = %v, want %v", exists, tt.kept)
			}
		})
	}
}

func TestSessionLine(t *testing.T) {
	t.Run("bound", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusPlanning, nil)
		if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
			t.Fatalf("Bind: %v", err)
		}
		got, err := s.SessionLine(platformZCode, "sess_a")
		if want := "[bonsai] session task: 12-20-demo (planning) → bonsai-plan"; err != nil || got != want {
			t.Errorf("SessionLine = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("bound through a candidate name", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusCoding, nil)
		if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
			t.Fatalf("Bind: %v", err)
		}
		got, err := s.SessionLine("", "sess_a")
		if want := "[bonsai] session task: 12-20-demo (coding) → bonsai-code"; err != nil || got != want {
			t.Errorf("SessionLine = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("status without a phase skill has no arrow", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", "paused", nil)
		if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
			t.Fatalf("Bind: %v", err)
		}
		got, err := s.SessionLine(platformZCode, "sess_a")
		if want := "[bonsai] session task: 12-20-demo (paused)"; err != nil || got != want {
			t.Errorf("SessionLine = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("unbound, one unfinished task is counted", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusPlanning, nil)
		addTask(t, s, "12-20-done", StatusFinished, nil)
		got, err := s.SessionLine(platformZCode, "sess_a")
		if want := "[bonsai] no session task · 1 unfinished · ask whether to start a task to track this work → /bonsai-start"; err != nil || got != want {
			t.Errorf("SessionLine = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("unbound, several unfinished tasks: counted, not listed", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusPlanning, nil)
		addTask(t, s, "12-20-demo2", StatusCoding, nil)
		got, err := s.SessionLine(platformZCode, "sess_a")
		if want := "[bonsai] no session task · 2 unfinished · ask whether to start a task to track this work → /bonsai-start"; err != nil || got != want {
			t.Errorf("SessionLine = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("unbound behind a stale record: one unfinished task left", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-done", StatusFinished, nil)
		addTask(t, s, "12-20-live", StatusReviewing, nil)
		if err := s.Bind("12-20-done", platformZCode, "sess_a"); err != nil {
			t.Fatalf("Bind: %v", err)
		}
		got, err := s.SessionLine(platformZCode, "sess_a")
		if want := "[bonsai] no session task · 1 unfinished · ask whether to start a task to track this work → /bonsai-start"; err != nil || got != want {
			t.Errorf("SessionLine = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("no unfinished task: the question without a count", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-done", StatusFinished, nil)
		got, err := s.SessionLine(platformZCode, "sess_a")
		if want := "[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start"; err != nil || got != want {
			t.Errorf("SessionLine = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("no tasks directory: the question without a count", func(t *testing.T) {
		s := newTestStore(t)
		if err := os.RemoveAll(s.tasksDir); err != nil {
			t.Fatal(err)
		}
		got, err := s.SessionLine(platformZCode, "sess_a")
		if want := "[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start"; err != nil || got != want {
			t.Errorf("SessionLine = %q, %v; want %q", got, err, want)
		}
	})

	t.Run("no session: silence", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusPlanning, nil)
		for _, id := range []string{"", "../x"} {
			got, err := s.SessionLine(platformZCode, id)
			if err != nil || got != "" {
				t.Errorf("SessionLine(%q) = %q, %v; want silence", id, got, err)
			}
		}
	})

	t.Run("a task.json that will not parse is reported and its record kept", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusPlanning, nil)
		addTask(t, s, "12-20-other", StatusPlanning, nil)
		if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
			t.Fatalf("Bind: %v", err)
		}
		if err := os.WriteFile(s.file("12-20-demo"), []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := s.SessionLine(platformZCode, "sess_a"); err == nil || got != "" {
			t.Errorf("SessionLine = %q, %v; want the parse error and no line", got, err)
		}
		if !sessionExists(s, "zcode-sess_a.json") {
			t.Error("the record of a task.json that will not parse was deleted")
		}
	})
}

// TestHookErrorLine pins the error line as written: the error as the CLI
// reports it, whole, between the fixed prefix and the one instruction.
func TestHookErrorLine(t *testing.T) {
	got := HookErrorLine(errors.New("parse .bonsai/tasks/x/task.json: boom"))
	if want := "[bonsai] hook error: parse .bonsai/tasks/x/task.json: boom · tell the user"; got != want {
		t.Errorf("HookErrorLine = %q; want %q", got, want)
	}
}

// TestAdvanceClearsSessionBindings covers a task's end of life for its
// sessions: reaching finished deletes every record naming the task and only
// those; an advance that stops short, or fails its gate, leaves them alone.
func TestAdvanceClearsSessionBindings(t *testing.T) {
	requireGit(t) // entering coding resolves HEAD on the way to a later status

	t.Run("reaching finished clears the task's records", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusFinishing, nil)
		addTask(t, s, "12-20-other", StatusFinishing, nil)
		for _, b := range []struct{ task, prefix, id string }{
			{"12-20-demo", platformZCode, "sess_a"},
			{"12-20-demo", "", "sess_b"},
			{"12-20-other", platformZCode, "sess_c"},
		} {
			if err := s.Bind(b.task, b.prefix, b.id); err != nil {
				t.Fatalf("Bind: %v", err)
			}
		}
		writeSession(t, s, "zcode-broken.json", "{not json")

		if _, err := s.Advance("12-20-demo", ""); err != nil {
			t.Fatalf("Advance: %v", err)
		}
		for file, kept := range map[string]bool{
			"zcode-sess_a.json": false,
			"sess_b.json":       false,
			"zcode-sess_c.json": true,
			"zcode-broken.json": true,
		} {
			if exists := sessionExists(s, file); exists != kept {
				t.Errorf("%s on disk = %v, want %v", file, exists, kept)
			}
		}
		if got, err := s.LookupBinding(platformZCode, "sess_c"); err != nil || got != "12-20-other" {
			t.Errorf("the other task's session = %q, %v; want 12-20-other", got, err)
		}
	})

	t.Run("finished without a sessions directory", func(t *testing.T) {
		s := newTestStore(t)
		addTask(t, s, "12-20-demo", StatusFinishing, nil)
		if _, err := s.Advance("12-20-demo", ""); err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if _, err := os.Stat(filepath.Join(s.root, ".bonsai", ".runtime")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("advance created .bonsai/.runtime, stat err = %v", err)
		}
	})

	t.Run("an advance short of finished keeps the record", func(t *testing.T) {
		s := newTestStore(t)
		gitRoot(t, s.root)
		addTask(t, s, "12-20-demo", StatusPlanning, gateFiles)
		if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
			t.Fatalf("Bind: %v", err)
		}
		if _, err := s.Advance("12-20-demo", ""); err != nil {
			t.Fatalf("Advance: %v", err)
		}
		if got, err := s.LookupBinding(platformZCode, "sess_a"); err != nil || got != "12-20-demo" {
			t.Errorf("session after planning→coding = %q, %v; want 12-20-demo", got, err)
		}
	})

	t.Run("a failed gate keeps the record", func(t *testing.T) {
		s := newTestStore(t)
		gitRoot(t, s.root)
		addTask(t, s, "12-20-demo", StatusPlanning, nil) // no gate files
		if err := s.Bind("12-20-demo", platformZCode, "sess_a"); err != nil {
			t.Fatalf("Bind: %v", err)
		}
		if _, err := s.Advance("12-20-demo", ""); err == nil {
			t.Fatal("Advance should fail the gate")
		}
		if got, err := s.LookupBinding(platformZCode, "sess_a"); err != nil || got != "12-20-demo" {
			t.Errorf("session after a failed gate = %q, %v; want 12-20-demo", got, err)
		}
	})
}

// TestSessionUnfinished keeps the model straight: the hook counts tasks the
// way Resolve's empty argument does — everything not finished.
func TestSessionUnfinished(t *testing.T) {
	s := newTestStore(t)
	addTask(t, s, "11-14-foo", StatusCoding, nil)
	addTask(t, s, "11-15-foo", StatusPlanning, nil)
	addTask(t, s, "11-16-bar", StatusFinished, nil)
	addTask(t, s, filepath.Join("archive", "2026-11", "11-01-old"), StatusFinished, nil)

	got, err := s.unfinished()
	if err != nil {
		t.Fatalf("unfinished: %v", err)
	}
	var dirs []string
	for _, e := range got {
		dirs = append(dirs, e.Dir)
	}
	if want := []string{"11-14-foo", "11-15-foo"}; !reflect.DeepEqual(dirs, want) {
		t.Errorf("unfinished = %v, want %v", dirs, want)
	}
}
