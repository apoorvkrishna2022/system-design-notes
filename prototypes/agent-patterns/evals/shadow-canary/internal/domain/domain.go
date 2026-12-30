// Package domain holds the types of a staged rollout.
package domain

// Request is one user request.
type Request struct {
	User, Text string
}

// Outcome is what was observed for one served request.
type Outcome struct {
	Valid     bool // the reply parsed
	Escalated bool // the user then asked for a human: only visible when served
}

// Metrics aggregates outcomes of one version.
type Metrics struct{ N, Invalid, Escalated int }

// Add records one outcome.
func (m *Metrics) Add(o Outcome) {
	m.N++
	if !o.Valid {
		m.Invalid++
	}
	if o.Escalated {
		m.Escalated++
	}
}
