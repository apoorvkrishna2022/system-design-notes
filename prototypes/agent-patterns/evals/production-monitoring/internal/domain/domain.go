// Package domain holds traces, scores and alerts.
package domain

// Trace is one production request and reply, stored after redaction.
type Trace struct {
	ID, Topic, Input, Reply string
	Flags                   []string // failed cheap checks
	Judged, JudgePass       bool
}

// Alert fires when a windowed rate crosses its limit.
type Alert struct {
	At     int // request number
	Metric string
	Value  float64
}
