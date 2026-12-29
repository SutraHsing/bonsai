package panel

import (
	"path/filepath"

	"github.com/SutraHsing/bonsai/internal/task"
)

// The snapshot is the JSON both panels render — extensions/zcode's page and
// extensions/openchamber's, from the same bytes. Every field is always
// present, so a view never probes: null where there is no object, an empty
// array where there is no list. The views compute nothing: skill, stages,
// baseShort, and worktreePath are worked out here, so both hosts draw the
// same thing.
type Snapshot struct {
	Directory string     `json:"directory"`
	SessionID string     `json:"sessionID"`
	Project   bool       `json:"project"`
	Binding   *Binding   `json:"binding"`
	Task      *TaskView  `json:"task"`
	Tasks     []TaskItem `json:"tasks"`
}

// Binding names the task the session works on.
type Binding struct {
	Task string `json:"task"`
}

// Stage is one lifecycle stage in the phase track, with where the task
// stands on it.
type Stage struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// TaskView is the session's bound task, when there is one.
type TaskView struct {
	Dir          string   `json:"dir"`
	Title        string   `json:"title"`
	Status       string   `json:"status"`
	StatusKnown  bool     `json:"statusKnown"`
	Skill        string   `json:"skill"`
	Stages       []Stage  `json:"stages"`
	Base         string   `json:"base"`
	BaseShort    string   `json:"baseShort"`
	Branch       string   `json:"branch"`
	Worktree     string   `json:"worktree"`
	WorktreePath string   `json:"worktreePath"`
	FinishedAt   string   `json:"finishedAt"`
	Artifacts    []docRef `json:"artifacts"`
}

// sessionRef is one binding session: which platform's sessions these are is
// the group's.
type sessionRef struct {
	ID      string `json:"id"`
	Current bool   `json:"current"`
}

// platformGroup is the sessions bound to one task from one platform.
type platformGroup struct {
	Platform string       `json:"platform"`
	Label    string       `json:"label"`
	Sessions []sessionRef `json:"sessions"`
}

// TaskItem is one unfinished task in the project's list.
type TaskItem struct {
	Dir       string          `json:"dir"`
	Title     string          `json:"title"`
	Status    string          `json:"status"`
	Bound     bool            `json:"bound"`
	Platforms []platformGroup `json:"platforms"`
}

// stageTrack is the five-stage track for a status: one stage per lifecycle
// step, passed before it, current at it, future after it. nil for a status
// outside the lifecycle — an unknown one has no track.
func stageTrack(status string) []Stage {
	current := -1
	for i, name := range stages {
		if name == status {
			current = i
			break
		}
	}
	if current < 0 {
		return nil
	}
	track := make([]Stage, 0, len(stages))
	for i, name := range stages {
		state := "future"
		switch {
		case i < current:
			state = "passed"
		case i == current:
			state = "current"
		}
		track = append(track, Stage{Name: name, State: state})
	}
	return track
}

// snapshot reads the project's state as it is now, from directory — the
// server's directory, whose project root is found fresh on every call, so a
// bonsai init between two calls is seen. Nothing is kept between calls:
// every field is computed from the disk as it stands.
func snapshot(directory, sessionID string) *Snapshot {
	root, err := task.FindRootFrom(directory)
	if err != nil {
		// Not a Bonsai project: the directory stands in for the root, and
		// everything but the directory name stays empty.
		root = orAbs(directory)
	}
	s := &Snapshot{
		Directory: root,
		SessionID: sessionID,
		Project:   err == nil,
		Tasks:     []TaskItem{},
	}
	if !s.Project {
		return s
	}
	tasksDir := filepath.Join(root, ".bonsai", "tasks")
	sessionsDir := filepath.Join(root, ".bonsai", ".runtime", "sessions")
	readRecord := func(name string) (string, bool) {
		return readTextFile(filepath.Join(sessionsDir, name))
	}
	unfinished, parsed := listTasks(tasksDir)
	readTask := func(dir string) *parsedTask { return parsed[dir] }

	boundDir, _, bound := resolve(sessionID, readRecord, readTask)
	groups := groupBindings(recordFileNames(sessionsDir), readRecord, readTask, sessionID)
	for _, dir := range unfinished {
		t := parsed[dir]
		item := TaskItem{
			Dir:    dir,
			Title:  t.title,
			Status: t.status,
			Bound:  dir == boundDir,
			// A task nobody is bound to lists with no platforms — an empty
			// array, not null.
			Platforms: groups[dir],
		}
		if item.Platforms == nil {
			item.Platforms = []platformGroup{}
		}
		s.Tasks = append(s.Tasks, item)
	}
	if !bound {
		return s
	}
	s.Binding = &Binding{Task: boundDir}
	t := parsed[boundDir]
	skill, _ := task.PhaseSkill(t.status)
	exists := func(name string) bool {
		return isRegularFile(filepath.Join(tasksDir, boundDir, name))
	}
	s.Task = &TaskView{
		Dir:          boundDir,
		Title:        t.title,
		Status:       t.status,
		StatusKnown:  t.statusKnown,
		Skill:        skill,
		Stages:       stageTrack(t.status),
		Base:         t.base,
		BaseShort:    shortBase(t.base),
		Branch:       t.branch,
		Worktree:     t.worktree,
		WorktreePath: resolveWorktreePath(root, t.worktree),
		FinishedAt:   t.finishedAt,
		Artifacts:    listArtifacts(boundDir, exists),
	}
	return s
}

// orAbs makes directory absolute when it can; a directory that cannot be
// made absolute is returned as is, since the snapshot has to name something.
func orAbs(directory string) string {
	if abs, err := filepath.Abs(directory); err == nil {
		return abs
	}
	return directory
}
