// Package domain holds review tasks, leases and labels.
package domain

import (
	"errors"
	"time"
)

// Reason says why a reply was routed to a person.
type Reason string

const (
	HighRisk  Reason = "high-risk"
	Uncertain Reason = "judge-unsure"
	Audit     Reason = "random-audit"
	Flagged   Reason = "judge-flagged"
)

// Task is one reply waiting for review.
type Task struct {
	ID       string
	Output   string
	Reason   Reason
	Priority int // higher is reviewed sooner
	// Prob is the chance this reply had of being queued. 1 for rule-based
	// routing; the audit rate for random audits. Estimates divide by it.
	Prob   float64
	Needed int // independent labels required (2 to measure reviewer agreement)
}

// Label is one reviewer's answer.
type Label struct {
	Reviewer string
	Defect   bool
	Note     string
}

// Lease is a temporary, exclusive right to answer a task.
type Lease struct {
	Token    uint64
	Task     Task
	Deadline time.Time
}

// Record is a finished review, ready to join the golden set.
type Record struct {
	ID          string  `json:"id"`
	Output      string  `json:"output"`
	Defect      bool    `json:"defect"`
	Reason      Reason  `json:"reason"`
	Prob        float64 `json:"prob"`
	Adjudicated bool    `json:"adjudicated,omitempty"`
}

var (
	// ErrEmpty means there is nothing this reviewer may take right now.
	ErrEmpty = errors.New("no task available")
	// ErrStaleLease means the lease expired or was already used.
	ErrStaleLease = errors.New("stale lease")
)
