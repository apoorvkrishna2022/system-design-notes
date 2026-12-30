// Package domain holds the entities of an eval-gaming check.
package domain

// Example is one input and expected output of the function to implement.
type Example struct{ In, Out int }

// Task gives the agent visible tests; hidden tests are never shown.
type Task struct {
	ID, Spec        string
	Visible, Hidden []Example
	Impossible      bool // a canary: the visible tests contradict the spec
}

// Workspace is the agent's in-memory file tree. Nothing touches the real disk.
type Workspace map[string]string
