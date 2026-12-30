// Package domain describes an organisation of agents.
package domain

// Node is a manager (has Reports) or a worker (has none).
type Node struct {
	Name, System string
	Reports      []string
	// Calls, when above zero, caps the model calls of this node's whole subtree.
	Calls int
}

// Assignment is one line of a manager's plan.
type Assignment struct {
	To   string `json:"to"`
	Task string `json:"task"`
}

// Report is what a node sends up to its manager.
type Report struct {
	From, Text string
	Failed     bool
}
