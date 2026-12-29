// Package task implements the Bonsai task lifecycle: task.json is the single
// source of truth for task state, and this package is its only writer.
package task

// Task is the task.json schema — the contract shared by skills, hooks, and
// future tooling.
type Task struct {
	Status     string `json:"status"`
	Title      string `json:"title"`
	Base       string `json:"base,omitempty"`       // full SHA of the commit the task's changes start from, read from HEAD once as the task enters coding
	Branch     string `json:"branch,omitempty"`     // branch the changes land on, read with Base; empty on a detached HEAD
	Worktree   string `json:"worktree,omitempty"`   // linked worktree holding the task's code, relative to the project root; recorded with Base and Branch, absent when the code is in the checkout itself
	FinishedAt string `json:"finishedAt,omitempty"` // RFC 3339, finished only
}

// Lifecycle states, strictly one-way in the order listed.
const (
	StatusPlanning  = "planning"
	StatusCoding    = "coding"
	StatusReviewing = "reviewing"
	StatusFinishing = "finishing"
	StatusFinished  = "finished"
)

// next maps each state to its successor; finished is terminal and has none.
var next = map[string]string{
	StatusPlanning:  StatusCoding,
	StatusCoding:    StatusReviewing,
	StatusReviewing: StatusFinishing,
	StatusFinishing: StatusFinished,
}

// phaseSkill maps a status to the phase skill that runs it: how the session
// hook routes a session back to its task's phase (bonsai-start's routing is
// prose in the skill, not this table). Every state with a successor has one;
// finished has none, here as in next.
var phaseSkill = map[string]string{
	StatusPlanning:  "bonsai-plan",
	StatusCoding:    "bonsai-code",
	StatusReviewing: "bonsai-review",
	StatusFinishing: "bonsai-finish",
}

// PhaseSkill returns the phase skill that runs status, and whether there is
// one: finished and a status outside the lifecycle have none. The session
// hook's line and the panels' phase tracks both name the skill from this one
// table, so the two never disagree.
func PhaseSkill(status string) (string, bool) {
	skill, ok := phaseSkill[status]
	return skill, ok
}
