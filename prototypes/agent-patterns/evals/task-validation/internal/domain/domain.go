// Package domain holds the entities of an audit of the eval itself.
package domain

// Task is an eval item with its grader and the evidence that the pair works.
type Task struct {
	ID, Prompt string
	Grade      func(output string) bool
	Reference  []string // outputs a domain expert accepts: all must pass
	KnownBad   []string // outputs that must fail
}

// Finding is one defect of a task or grader.
type Finding struct{ TaskID, Problem string }
