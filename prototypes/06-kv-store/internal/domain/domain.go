// Package domain holds the values of the key-value store. It imports no other
// layer.
package domain

import "errors"

// Quorum is the tunable consistency setting of the chapter.
type Quorum struct {
	N, W, R int
	Sloppy  bool // sloppy quorum with hinted handoff
	Repair  bool // read repair
}

// Result describes one client operation.
type Result struct {
	Coordinator string    `json:"coordinator"`
	Versions    []Version `json:"-"`
	Context     VClock    `json:"context,omitempty"`
	Replicas    []string  `json:"replicas"` // who answered, fastest first
	Hinted      []string  `json:"hinted,omitempty"`
	LatencyMs   int       `json:"simulatedLatencyMs"`
}

// Hint is data a node holds on behalf of an unreachable one.
type Hint struct {
	Target, Key string
	Versions    []Version
}

// SyncStats is the cost of anti-entropy.
type SyncStats struct {
	HashesCompared int `json:"hashesCompared"`
	KeysShared     int `json:"keysShared"` // what a naive full copy would send
	KeysSent       int `json:"keysSent"`
}

// NodeStatus is one row of the cluster overview.
type NodeStatus struct {
	ID       string   `json:"id"`
	Zone     string   `json:"zone"`
	Up       bool     `json:"up"`
	Keys     int      `json:"keys"`
	Hints    int      `json:"hints"`
	Suspects []string `json:"suspects"`
}

// Errors callers can test for.
var (
	ErrQuorum      = errors.New("quorum not reached")
	ErrUnknownNode = errors.New("unknown node")
)
