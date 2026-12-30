// Package domain describes a conversation that agents pass between them.
package domain

import kit "prototypes/agent-patterns/internal/agentkit"

// Session is one user's conversation and who currently owns it.
type Session struct {
	ID      string
	Active  string
	History []kit.Message
	Path    []string // every agent that has owned it, in order
	Human   bool     // escalated: no agent may answer any more
}
