// Package domain holds the code-review vocabulary.
package domain

// Change is a labelled example: Bugs lists the defects a human knows about.
type Change struct {
	ID, Diff string
	Bugs     []string
}
