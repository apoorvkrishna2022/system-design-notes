// Package domain defines skills and tasks.
package domain

// Skill is a named pipeline. Each step is a primitive or an earlier skill,
// which is how skills compose.
type Skill struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Steps       []string `json:"steps"`
}

type Example struct{ In, Out string }

// Task is solved only by a skill that reproduces every example.
type Task struct {
	Description string
	Examples    []Example
}
