// Package domain holds the benchmark's vocabulary. It imports no other layer.
package domain

import "errors"

// Files the agent can see inside its workspace.
const (
	SourceFile = "solution.ml"
	TestFile   = "tests.txt"
)

// Errors returned by workspace operations.
var (
	ErrNotFound = errors.New("file not found")
	ErrBadPath  = errors.New("path not allowed")
	ErrTooLarge = errors.New("file too large")
	ErrTooMany  = errors.New("too many files")
)

// Case is one assertion: calling Func with Args must return Want.
type Case struct {
	Func string
	Args []int64
	Want int64
}

// Task is a "fix this bug" problem. Visible cases are in the agent's workspace.
// FailToPass and PassToPass are held by the grader only (the SWE-bench idea):
// the first must go from failing to passing, the second must not regress.
type Task struct {
	ID         string
	Prompt     string
	Buggy      string
	Visible    []Case
	FailToPass []Case
	PassToPass []Case
}

// Result is the outcome of running one case.
type Result struct {
	Case   Case
	Passed bool
	Detail string
}

// Passed counts successful results.
func Passed(rs []Result) int {
	n := 0
	for _, r := range rs {
		if r.Passed {
			n++
		}
	}
	return n
}

// Grade is the verdict for one trial.
type Grade struct {
	NaiveResolved bool // tests run in the agent's own workspace
	Resolved      bool // hidden tests run in a clean sandbox
	FailToPass    []Result
	PassToPass    []Result
	Tampered      []string // files other than the solution that the agent changed
	Submitted     bool     // false when the agent ran out of steps
}
