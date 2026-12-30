// Reading .bonsai: session ids, binding records and the platforms they name,
// task directories, the lifecycle's five stages, and the task docs. The rules
// are extensions/openchamber's state.js, ported one for one, and so are
// state.js's test cases — they are the reviewed rules, and this is their one
// Go reading.
//
// Everything here is read-only. Unlike internal/task's own lookup, a stale or
// broken binding record stays on disk — the panel is a viewer, not a
// maintainer, and deleting is internal/task's to do.
package panel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SutraHsing/bonsai/internal/task"
)

// docNames are the task docs, in the order the panel lists them. Any subset
// may exist.
var docNames = []string{"prd.md", "design.md", "implement.md"}

// stages is the lifecycle, strictly one-way in this order; finished is
// terminal (internal/task, task.go).
var stages = []string{
	task.StatusPlanning,
	task.StatusCoding,
	task.StatusReviewing,
	task.StatusFinishing,
	task.StatusFinished,
}

// statusFinished is the one state a task may not be bound to.
const statusFinished = task.StatusFinished

// platform is one binding record prefix the panel shows, with its display
// label. The slice is the fixed order the panel shows the platforms in, and
// unknown, always last, covers a record with no known prefix. workbuddy is
// not internal/task's yet: this package recognizes it itself.
type platform struct{ id, label string }

var platforms = []platform{
	{"claude", "Claude Code"},
	{"opencode", "OpenCode"},
	{"zcode", "ZCode"},
	{"mcode", "MCode"},
	{"workbuddy", "WorkBuddy"},
	{"unknown", "Unknown"},
}

// validSessionID reports whether id is a session id Bonsai accepts: 1 to 128
// letters, digits, underscores, or hyphens (internal/task, validSessionID).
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

// bindingNames lists the names a session's record may have under
// .bonsai/.runtime/sessions, in the order they are tried. Fixed order, unlike
// the CLI's: a scan does not know each id's platform, so no session's own
// prefix can come first (internal/task, bindingNames).
func bindingNames(id string) []string {
	return []string{
		"opencode-" + id + ".json",
		id + ".json",
		"zcode-" + id + ".json",
		"claude-" + id + ".json",
		"mcode-" + id + ".json",
		"workbuddy-" + id + ".json",
	}
}

// parseRecordName parses a binding record's file name into its platform and
// session id; ok=false when the name is not a record's. A known prefix
// followed by a valid session id wins over reading the whole stem as an
// unprefixed id; when the remainder is empty or invalid the whole stem is
// tried instead, so claude-.json is the unknown session claude-. Whether the
// entry is a file at all is the caller's to check.
func parseRecordName(name string) (plat, id string, ok bool) {
	stem, found := strings.CutSuffix(name, ".json")
	if !found || stem == "" {
		return "", "", false
	}
	for _, p := range platforms {
		if p.id == "unknown" {
			continue
		}
		if rest, has := strings.CutPrefix(stem, p.id+"-"); has && validSessionID(rest) {
			return p.id, rest, true
		}
	}
	if validSessionID(stem) {
		return "unknown", stem, true
	}
	return "", "", false
}

// plainTaskDir reports whether name can be that of a task directory directly
// under .bonsai/tasks — the only name a record may hold
// (internal/task, plainTaskDir). One path element, and both separators are
// refused everywhere: the name also arrives from a record another machine
// wrote, and from an HTTP query value on the OpenChamber service.
func plainTaskDir(name string) bool {
	if name == "" || name == "." || name == ".." || name == "archive" {
		return false
	}
	return !strings.ContainsAny(name, "/\\\x00")
}

// parsedTask is one task.json as the snapshot carries it: the six string
// fields, absent or null ones empty, and statusKnown saying whether status is
// one of the five lifecycle states.
type parsedTask struct {
	status, title, base, branch, worktree, finishedAt string
	statusKnown                                       bool
}

// isUnfinished reports whether a parsed task is one a session may be bound
// to: a task at all, and not finished. finished is terminal, and Bonsai
// unbinds a session from it as it archives the task; a record still naming it
// is stale.
func isUnfinished(t *parsedTask) bool {
	return t != nil && t.status != statusFinished
}

// isObject reports whether text decodes from a JSON object: Go's decoder
// turns a whole-document null into a zero value and would pass it, so the
// first non-blank byte decides.
func isObject(text string) bool {
	return strings.HasPrefix(strings.TrimLeft(text, " \t\r\n"), "{")
}

// parseRecord parses a binding record's text into the task directory it
// names; ok=false when the text is not a record: not JSON, not an object, or
// a task that is not a string. Whether the name is a task directory is for
// plainTaskDir; whether that task is live is for the binding scan.
func parseRecord(text string) (dir string, ok bool) {
	if !isObject(text) {
		return "", false
	}
	var b struct {
		Task *string `json:"task"`
	}
	if json.Unmarshal([]byte(text), &b) != nil || b.Task == nil {
		return "", false
	}
	return *b.Task, true
}

// parseTask parses task.json's text; ok=false when the file is not a
// task.json Bonsai could have written: not JSON, not an object, or a field of
// another type than its string. Unknown fields are ignored, as Go decodes
// them (internal/task, Task).
func parseTask(text string) (parsedTask, bool) {
	var t parsedTask
	if !isObject(text) {
		return t, false
	}
	var raw struct {
		Status     *string `json:"status"`
		Title      *string `json:"title"`
		Base       *string `json:"base"`
		Branch     *string `json:"branch"`
		Worktree   *string `json:"worktree"`
		FinishedAt *string `json:"finishedAt"`
	}
	if json.Unmarshal([]byte(text), &raw) != nil {
		return t, false
	}
	if raw.Status != nil {
		t.status = *raw.Status
	}
	if raw.Title != nil {
		t.title = *raw.Title
	}
	if raw.Base != nil {
		t.base = *raw.Base
	}
	if raw.Branch != nil {
		t.branch = *raw.Branch
	}
	if raw.Worktree != nil {
		t.worktree = *raw.Worktree
	}
	if raw.FinishedAt != nil {
		t.finishedAt = *raw.FinishedAt
	}
	t.statusKnown = slices.Contains(stages, t.status)
	return t, true
}

// recordReader reads one binding record's text; ok=false when there is none —
// missing or unreadable is all "nothing here", and no binding fails for one.
type recordReader func(name string) (text string, ok bool)

// taskReader reads one task directory's parsed task.json; nil when there is
// no readable one.
type taskReader func(dir string) *parsedTask

// resolve decides the task a session is bound to: the first candidate record
// that exists is the record whatever it says, and one that will not parse,
// names no plain task directory, or names a missing, broken, or finished task
// is no binding — later candidates are not tried, whatever they hold. It also
// returns the winning record's file name, whose prefix names the platform.
// Nothing is removed here: records are never the panel's to delete.
func resolve(id string, readRecord recordReader, readTask taskReader) (dir, record string, ok bool) {
	if !validSessionID(id) {
		return "", "", false
	}
	for _, name := range bindingNames(id) {
		text, found := readRecord(name)
		if !found {
			continue
		}
		taskDir, isRecord := parseRecord(text)
		if !isRecord || !plainTaskDir(taskDir) {
			return "", "", false
		}
		t := readTask(taskDir)
		if !isUnfinished(t) {
			return "", "", false
		}
		return taskDir, name, true
	}
	return "", "", false
}

// groupBindings collects every valid binding among the sessions directory's
// entry names, grouped by task directory: task → platforms in the fixed
// order, each with its sessions sorted by id and current marking the session
// whose id is sessionID. A name that is not a record's is ignored; for each
// unique session id the first readable candidate record decides, with the
// platform from that record's own file-name prefix, and one that is broken,
// names no plain task directory, or names a missing, broken, or finished task
// drops the session without trying later candidates.
func groupBindings(names []string, readRecord recordReader, readTask taskReader, sessionID string) map[string][]platformGroup {
	ids := map[string]bool{}
	for _, name := range names {
		if _, id, ok := parseRecordName(name); ok {
			ids[id] = true
		}
	}
	// The ids are resolved in byte order, not in the map's order: the reads a
	// scan makes should not depend on which way the iteration happens to go.
	unique := make([]string, 0, len(ids))
	for id := range ids {
		unique = append(unique, id)
	}
	slices.Sort(unique)
	byTask := map[string]map[string][]string{}
	for _, id := range unique {
		dir, record, ok := resolve(id, readRecord, readTask)
		if !ok {
			continue
		}
		plat, _, _ := parseRecordName(record)
		platformsOfTask := byTask[dir]
		if platformsOfTask == nil {
			platformsOfTask = map[string][]string{}
			byTask[dir] = platformsOfTask
		}
		platformsOfTask[plat] = append(platformsOfTask[plat], id)
	}
	grouped := map[string][]platformGroup{}
	for dir, platformsOfTask := range byTask {
		groups := []platformGroup{}
		for _, p := range platforms {
			sessions, has := platformsOfTask[p.id]
			if !has {
				continue
			}
			slices.Sort(sessions)
			refs := make([]sessionRef, 0, len(sessions))
			for _, id := range sessions {
				refs = append(refs, sessionRef{ID: id, Current: id == sessionID})
			}
			groups = append(groups, platformGroup{Platform: p.id, Label: p.label, Sessions: refs})
		}
		grouped[dir] = groups
	}
	return grouped
}

// readTextFile reads a small text file; ok=false when there is none to read —
// missing, a directory, unreadable. To the snapshot they are all "nothing
// here": a binding or task that cannot be read is no binding or no task.
func readTextFile(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return string(data), true
}

// isRegularFile reports whether path is there and a plain file.
func isRegularFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}

// listTasks lists the unfinished tasks directly under tasksDir, by directory
// name in byte order, skipping the archive and anything that is not a
// directory, and parses every readable task.json — a broken one skips its
// task here rather than failing the list, and a missing tasks directory is no
// tasks. The parsed map backs the binding scan's task reads.
func listTasks(tasksDir string) (unfinished []string, parsed map[string]*parsedTask) {
	parsed = map[string]*parsedTask{}
	entries, err := os.ReadDir(tasksDir)
	if err != nil {
		return nil, parsed
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && e.Name() != "archive" {
			dirs = append(dirs, e.Name())
		}
	}
	slices.Sort(dirs)
	for _, dir := range dirs {
		if text, ok := readTextFile(filepath.Join(tasksDir, dir, "task.json")); ok {
			if t, ok := parseTask(text); ok {
				parsed[dir] = &t
			}
		}
	}
	for _, dir := range dirs {
		if isUnfinished(parsed[dir]) {
			unfinished = append(unfinished, dir)
		}
	}
	return unfinished, parsed
}

// recordFileNames lists the sessions directory's regular files — the entries
// the grouping offers. A directory that merely looks like a record is not
// one, so only entries that are files are offered.
func recordFileNames(sessionsDir string) []string {
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.Type().IsRegular() {
			names = append(names, e.Name())
		}
	}
	return names
}

// artifactPath is where a task doc lives, relative to the project root and
// slash-separated whatever the host's separator is.
func artifactPath(dir, name string) string {
	return ".bonsai/tasks/" + dir + "/" + name
}

// docRef is one task doc: its name and where it lives.
type docRef struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// listArtifacts lists the task docs that exist, in docNames order; exists
// says whether the file is there. A task that wrote only prd.md lists only
// prd.md — there are no placeholders for the ones not written.
func listArtifacts(dir string, exists func(name string) bool) []docRef {
	artifacts := []docRef{}
	for _, name := range docNames {
		if exists(name) {
			artifacts = append(artifacts, docRef{Name: name, Path: artifactPath(dir, name)})
		}
	}
	return artifacts
}

// shortBase is the short SHA the panel shows for base: its first seven bytes.
func shortBase(base string) string {
	if len(base) > 7 {
		return base[:7]
	}
	return base
}

// resolveWorktreePath computes the absolute worktree path the panel copies,
// extensions/openchamber state.js resolveWorktreePath's algorithm as it
// stands: an absolute worktree stays as it is, whatever the operating system
// would say; a relative one is resolved against the project root and
// normalized; an empty one is the project root itself, where the main
// checkout lives. The result's separator follows the directory's spelling,
// not the operating system's.
func resolveWorktreePath(directory, worktree string) string {
	root, value := directory, worktree
	if value == "" {
		return root
	}
	if isAbsoluteEither(value) {
		return value
	}
	if root == "" {
		return value
	}
	windows := isAbsoluteEither(root) && (isDrivePath(root) || strings.HasPrefix(root, `\\`))
	slash := func(p string) string {
		if windows {
			return strings.ReplaceAll(p, `\`, `/`)
		}
		return p
	}
	combined := slash(root) + "/" + slash(value)
	prefix, rest := "", combined
	if windows {
		if drive, ok := drivePrefix(combined); ok {
			prefix, rest = drive, combined[len(drive):]
		} else if unc, ok := uncPrefix(combined); ok {
			prefix, rest = unc, combined[len(unc):]
		}
	} else if strings.HasPrefix(combined, "/") {
		prefix, rest = "/", combined[1:]
	}
	var segments []string
	for _, segment := range strings.Split(rest, "/") {
		switch {
		case segment == "" || segment == ".":
		case segment == "..":
			if len(segments) > 0 {
				segments = segments[:len(segments)-1]
			}
		default:
			segments = append(segments, segment)
		}
	}
	out := prefix + strings.Join(segments, "/")
	separator := "/"
	if windows && strings.Contains(root, `\`) {
		separator = `\`
	}
	if separator != "/" {
		return strings.ReplaceAll(out, "/", separator)
	}
	return out
}

// isAbsoluteEither reports whether path is absolute in either separator
// style: a POSIX slash, a Windows drive letter, or a UNC share — the same on
// every operating system.
func isAbsoluteEither(path string) bool {
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\\`) {
		return true
	}
	return isDrivePath(path)
}

// isDrivePath reports whether path opens with a Windows drive letter and a
// separator.
func isDrivePath(path string) bool {
	if len(path) < 3 {
		return false
	}
	c := path[0]
	drive := 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
	return drive && path[1] == ':' && (path[2] == '/' || path[2] == '\\')
}

// drivePrefix returns path's "C:/" opening, ok=false when there is none.
func drivePrefix(path string) (string, bool) {
	if len(path) >= 3 && path[1] == ':' && path[2] == '/' && ('a' <= path[0] && path[0] <= 'z' || 'A' <= path[0] && path[0] <= 'Z') {
		return path[:3], true
	}
	return "", false
}

// uncPrefix returns path's "//host/share/" opening, ok=false when there is
// none — both slashes the reference requires, the trailing one optional.
func uncPrefix(path string) (string, bool) {
	if !strings.HasPrefix(path, "//") {
		return "", false
	}
	rest := path[2:]
	host, afterHost, found := strings.Cut(rest, "/")
	if !found || host == "" {
		return "", false
	}
	share, _, found := strings.Cut(afterHost, "/")
	if !found || share == "" {
		return "", false
	}
	return "//" + host + "/" + share + "/", true
}
