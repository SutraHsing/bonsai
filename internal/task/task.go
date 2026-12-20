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
