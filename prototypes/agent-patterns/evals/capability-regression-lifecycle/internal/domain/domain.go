// Package domain holds the entities of an eval suite that evolves over releases.
package domain

// Suite says how a task is used.
type Suite string

const (
	Capability Suite = "capability" // a hill to climb: failures are expected
	Regression Suite = "regression" // once mastered: failures block a release
)

// Task is one eval task and its history.
type Task struct {
	ID     string `json:"id"`
	Prompt string `json:"prompt"`
	Want   string `json:"want"`
	Suite  Suite  `json:"suite"`
	Streak int    `json:"streak"` // consecutive releases passing every trial
	Runs   int    `json:"runs"`   // releases evaluated so far
	Ever   bool   `json:"ever"`   // has any trial ever passed?
}

// Result is one task in one release.
type Result struct {
	ID             string
	Suite          Suite // suite at the time of the run
	Passed, Trials int
}

// Release is the gate decision for one model version.
type Release struct {
	Name      string
	Results   []Result
	Blocked   []string // regression tasks that failed
	Graduated []string
	Saturated bool
	Suspect   []string // never passed: check the task before blaming the model
}
