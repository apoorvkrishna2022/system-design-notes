// Package domain describes layered proposals.
package domain

// Proposal is one agent's output at one layer.
type Proposal struct {
	Layer       int
	Agent, Text string
}
