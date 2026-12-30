// Package domain holds the types of error analysis.
package domain

// Trace is one logged interaction. Note is the reviewer's free-text "open
// coding" remark; empty means the trace was fine.
type Trace struct {
	ID       int
	Input    string
	Output   string
	Note     string
	Severity int // 1 cosmetic .. 5 harmful, given by the reviewer
}

// Category is one bucket of the taxonomy built during "axial coding".
type Category struct {
	Name, Meaning string
}
