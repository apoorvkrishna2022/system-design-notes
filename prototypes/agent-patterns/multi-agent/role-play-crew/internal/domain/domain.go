// Package domain describes a crew: roles and the tasks they own.
package domain

// Role is a persona. It is only prompt text: nothing enforces it but checks.
type Role struct{ Name, Title, Goal, Backstory string }

// Task belongs to a role and may read the output of earlier tasks.
type Task struct {
	ID, Role, Description string
	Needs                 []string
}
