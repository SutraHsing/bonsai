package task

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// The platforms a binding record's file name is prefixed with; an
// unidentified harness gets no prefix. PlatformMCode is exported for
// cmd/bonsai, which formats the hook's output by platform.
const (
	platformClaude   = "claude"
	platformZCode    = "zcode"
	PlatformMCode    = "mcode"
	platformOpenCode = "opencode"
)

// SessionIdentity reads the session id and its platform from the harness
// environment through getenv, an empty value counting as unset. OpenCode
// comes first: its shell tool sets OPENCODE and OPENCODE_SESSION_ID on every
// command it runs, which is to say that it is OpenCode running this command
// now, whereas CLAUDECODE may only be there because the OpenCode server
// inherits the environment of whatever session started it. The price is
// known and taken: a Claude Code, ZCode, or MCode started from an OpenCode
// session's shell inherits both variables, passes for OpenCode, and binds
// to the outer OpenCode session's id. Then the harness is told and only
// after that is its own variable read: a Claude Code started from a ZCode
// session inherits ZCode's CLAUDE_SESSION_ID, so two different ids sit side
// by side, and reading CLAUDE_SESSION_ID first would bind the Claude Code
// session to the ZCode id. MCode comes before ZCODE_SESSION_ID for the same
// reason: an MCode session started inside ZCode inherits ZCode's id, and
// binding the MCode session to it would tie it to the outer session.
//
//	OPENCODE set          OpenCode, OPENCODE_SESSION_ID, platform opencode
//	CLAUDECODE set        Claude Code, CLAUDE_CODE_SESSION_ID, platform claude
//	else MCode flag set   MCode, no id, platform mcode
//	else ZCODE_SESSION_ID ZCode, that value, platform zcode
//	else CLAUDE_SESSION_ID — no prefix
//
// MCode's flags are MCODE_APP_SCHEME (in its shell), MINIMAX_HOOKS_DIR and
// MINIMAX_PROJECT_DIR (in its hook subprocess): any one non-empty identifies
// MCode, and none carries a session id — MCode has no session-id environment
// variable, its id comes from the hook's stdin or --session.
//
// An id outside the whitelist voids its source, platform included: both come
// back empty rather than fall through to the next harness's variable.
func SessionIdentity(getenv func(string) string) (id, platform string) {
	switch {
	case getenv("OPENCODE") != "":
		return takeSessionID(getenv("OPENCODE_SESSION_ID"), platformOpenCode)
	case getenv("CLAUDECODE") != "":
		return takeSessionID(getenv("CLAUDE_CODE_SESSION_ID"), platformClaude)
	case getenv("MCODE_APP_SCHEME") != "" || getenv("MINIMAX_HOOKS_DIR") != "" || getenv("MINIMAX_PROJECT_DIR") != "":
		return "", PlatformMCode
	case getenv("ZCODE_SESSION_ID") != "":
		return takeSessionID(getenv("ZCODE_SESSION_ID"), platformZCode)
	default:
		return takeSessionID(getenv("CLAUDE_SESSION_ID"), "")
	}
}

func takeSessionID(id, platform string) (string, string) {
	if !validSessionID(id) {
		return "", ""
	}
	return id, platform
}

// ResolveSession picks the session id from sources in order — the hook's are
// its stdin, the environment, the --session flag; bind's are the flag, the
// environment. The first valid id wins, and an invalid one (absent, empty, or
// malformed) voids only its own source, so a broken source cannot shadow a
// good one; none valid is no session, both empty.
//
// envID and envPlatform are SessionIdentity's. On MCode the prefix is always
// mcode: MCode exports no session id, so the chosen id can only come from the
// hook's stdin or --session and never equals the always-empty envID. On the
// other platforms the prefix is the environment's platform, and only when the
// chosen id is the environment's own: an id from another source says nothing
// about which harness runs the session, so its record is written without one
// — and found again through the candidate names.
func ResolveSession(envID, envPlatform string, sources ...string) (id, prefix string) {
	i := slices.IndexFunc(sources, validSessionID)
	if i < 0 {
		return "", ""
	}
	id = sources[i]
	if envPlatform == PlatformMCode {
		return id, PlatformMCode
	}
	if id == envID {
		prefix = envPlatform
	}
	return id, prefix
}

// HookSessionID reads the session id from a SessionStart hook's stdin JSON.
// Both harnesses name their own id there, which makes it the most reliable
// source; empty, unreadable, or malformed input — or an id that is not a
// string — leaves the source empty.
func HookSessionID(r io.Reader) string {
	data, err := io.ReadAll(r)
	if err != nil {
		return ""
	}
	var in struct {
		SessionID string `json:"session_id"`
	}
	if json.Unmarshal(data, &in) != nil {
		return ""
	}
	return in.SessionID
}

// validSessionID reports whether id is safe as a file name under the sessions
// directory: 1 to 128 letters, digits, underscores, or hyphens — nothing that
// separates path components, nothing else to escape.
func validSessionID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for i := range len(id) {
		if c := id[i]; !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// binding is a session record's content: the one task the session works on.
type binding struct {
	Task string `json:"task"`
}

func (s *Store) sessionsDir() string {
	return filepath.Join(s.root, ".bonsai", ".runtime", "sessions")
}

// sessionFile is the record's name for a session: <prefix>-<id>.json, or
// <id>.json when the platform is unknown.
func sessionFile(prefix, id string) string {
	if prefix == "" {
		return id + ".json"
	}
	return prefix + "-" + id + ".json"
}

// bindingNames lists the names a session's record may have: the exact one
// first, then the others of <id>.json, zcode-<id>.json, claude-<id>.json,
// mcode-<id>.json, opencode-<id>.json. bind and the hook can disagree about
// the platform (an id picked from stdin carries no prefix; bind's comes from
// the environment), and the record has to be found either way. The names are
// spelled out rather than matched by suffix: a -<id>.json glob would also
// catch zcode-a-<id>.json.
func bindingNames(prefix, id string) []string {
	names := []string{sessionFile(prefix, id)}
	for _, candidate := range []string{
		id + ".json",
		platformZCode + "-" + id + ".json",
		platformClaude + "-" + id + ".json",
		PlatformMCode + "-" + id + ".json",
		platformOpenCode + "-" + id + ".json",
	} {
		if candidate != names[0] {
			names = append(names, candidate)
		}
	}
	return names
}

// Bind records that the session works on the task in directory name,
// replacing an earlier binding — one session works on one task at a time.
// The id is validated first, since it becomes a file name. The sessions
// directory and the .gitignore that keeps .bonsai/.runtime out of git are
// created as needed. The write is plain, like task.json's: sessions write
// their own files only, so there is nothing to lock, and a reader meeting a
// torn record treats it as no binding.
func (s *Store) Bind(name, prefix, id string) error {
	if !validSessionID(id) {
		return fmt.Errorf("invalid session id %q", id)
	}
	if err := os.MkdirAll(s.sessionsDir(), 0o755); err != nil {
		return err
	}
	runtimeDir := filepath.Join(s.root, ".bonsai", ".runtime")
	gitignore := filepath.Join(runtimeDir, ".gitignore")
	switch _, err := os.Stat(gitignore); {
	case errors.Is(err, os.ErrNotExist):
		if err := os.WriteFile(gitignore, []byte("*\n"), 0o644); err != nil {
			return err
		}
	case err != nil:
		return err
	}
	data, err := json.MarshalIndent(binding{Task: name}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.sessionsDir(), sessionFile(prefix, id)), append(data, '\n'), 0o644)
}

// LookupBinding returns the unfinished task the session is bound to, "" when
// it is bound to none. The exact record name is read first, then the other
// candidate names (bindingNames); the first name that exists is the record,
// and one that fails to parse counts as no binding while staying on disk —
// it is not ours to delete, and it hides no candidate behind it.
//
// A record pointing at no task directory, or at a finished task, is stale:
// it is deleted and reported as no binding. A task.json that fails to parse
// keeps its record. err is for what none of these cover.
func (s *Store) LookupBinding(prefix, id string) (string, error) {
	name, _, err := s.lookupBinding(prefix, id)
	return name, err
}

// lookupBinding is LookupBinding that also hands back the task it loaded,
// saving SessionLine a second read.
func (s *Store) lookupBinding(prefix, id string) (string, Task, error) {
	if !validSessionID(id) {
		return "", Task{}, nil
	}
	for _, file := range bindingNames(prefix, id) {
		path := filepath.Join(s.sessionsDir(), file)
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", Task{}, err
		}
		var b binding
		if json.Unmarshal(data, &b) != nil {
			return "", Task{}, nil
		}
		return s.liveBinding(path, b.Task)
	}
	return "", Task{}, nil
}

// plainTaskDir reports whether name can be that of a task directory directly
// under .bonsai/tasks — the names List lists, and so the only names a record
// may hold: Bind records what Resolve picks from that list, and a record the
// lookup will not follow is never written. One path element: no NUL and none
// of this system's path separators, a backslash being a name character
// wherever it separates nothing. And not the archive, which List skips.
func plainTaskDir(name string) bool {
	if name == "" || name == "." || name == ".." || name == "archive" {
		return false
	}
	for i := range len(name) {
		if name[i] == 0 || os.IsPathSeparator(name[i]) {
			return false
		}
	}
	return true
}

// liveBinding reads the task a record at path names. A name that is not a
// plain task directory name (plainTaskDir) names no task this store lists,
// so the record is stale like one whose directory is gone — removed, and not
// followed out of .bonsai/tasks. A finished task the same. A task.json that
// will not parse leaves the record alone.
func (s *Store) liveBinding(path, name string) (string, Task, error) {
	if !plainTaskDir(name) {
		return "", Task{}, os.Remove(path)
	}
	data, err := os.ReadFile(s.file(name))
	if errors.Is(err, os.ErrNotExist) {
		return "", Task{}, os.Remove(path)
	}
	if err != nil {
		return "", Task{}, err
	}
	var t Task
	if json.Unmarshal(data, &t) != nil {
		return "", Task{}, nil
	}
	if t.Status == StatusFinished {
		return "", Task{}, os.Remove(path)
	}
	return name, t, nil
}

// unbind removes every session record naming the task in directory name: the
// task is over, and no session should be led back to it. Best effort — a
// record that fails to parse is skipped (the hook prunes it once stale), and
// a failure here never undoes the finished transition.
func (s *Store) unbind(name string) {
	entries, err := os.ReadDir(s.sessionsDir())
	if err != nil {
		return
	}
	for _, e := range entries {
		path := filepath.Join(s.sessionsDir(), e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var b binding
		if json.Unmarshal(data, &b) == nil && b.Task == name {
			os.Remove(path)
		}
	}
}

// SessionLine renders the line the SessionStart hook injects — "" when there
// is no session id to look a binding up by:
//
//	[bonsai] session task: <dir> (<status>) → <phase skill>
//	[bonsai] no session task · <N> unfinished · ask whether to start a task to track this work → /bonsai-start
//	[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start
//
// A session bound to a live task hears the task and its phase skill; a
// status outside phaseSkill prints without the arrow. A session bound to
// none is told to ask whether to start a task to track the work, and where
// to start one: with the count of unfinished tasks when there are any, and
// without a count — but not silently — when none is waiting. The count is
// not a list: a long list would spend context and attention at every
// session boundary, and /bonsai-start lists them all when it runs anyway.
func (s *Store) SessionLine(prefix, id string) (string, error) {
	if !validSessionID(id) {
		return "", nil
	}
	name, t, err := s.lookupBinding(prefix, id)
	if err != nil {
		return "", err
	}
	if name != "" {
		line := fmt.Sprintf("[bonsai] session task: %s (%s)", name, t.Status)
		if skill, ok := phaseSkill[t.Status]; ok {
			line += " → " + skill
		}
		return line, nil
	}
	unfinished, err := s.unfinished()
	if err != nil {
		return "", err
	}
	if n := len(unfinished); n > 0 {
		return fmt.Sprintf("[bonsai] no session task · %d unfinished · ask whether to start a task to track this work → /bonsai-start", n), nil
	}
	return "[bonsai] no session task · ask whether to start a task to track this work → /bonsai-start", nil
}

// HookErrorLine renders the line the SessionStart hook injects when the store
// would not give it its line — the error as the CLI reports it, and the one
// thing left to do with it:
//
//	[bonsai] hook error: <error> · tell the user
//
// It takes the line's place on stdout, since stdout is what a harness reads
// back from a hook that exits 0. The error text is not reworded: it is what
// the other commands report too.
func HookErrorLine(err error) string {
	return fmt.Sprintf("[bonsai] hook error: %v · tell the user", err)
}

// unfinished lists the unfinished tasks; a project without a tasks directory
// has none.
func (s *Store) unfinished() ([]Entry, error) {
	if _, err := os.Stat(s.tasksDir); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	entries, err := s.List()
	if err != nil {
		return nil, err
	}
	var live []Entry
	for _, e := range entries {
		if e.Task.Status != StatusFinished {
			live = append(live, e)
		}
	}
	return live, nil
}
