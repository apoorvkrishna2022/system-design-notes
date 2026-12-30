// Package domain holds the types of the approval workflow. It imports no other
// layer.
package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Status of an approval request.
type Status string

// A request moves pending -> approved or rejected, then approved -> executed.
const (
	Pending  Status = "pending"
	Approved Status = "approved"
	Rejected Status = "rejected"
	Executed Status = "executed"
)

// Decision is what a reviewer answers.
type Decision struct {
	Approve  bool
	Reviewer string
	Note     string
	// EditedArgs, when set, replaces the arguments the model proposed.
	EditedArgs []byte
}

// Run is a paused agent: everything needed to continue it later, possibly in
// another process.
type Run struct {
	ID      string        `json:"id"`
	History []kit.Message `json:"history"`
	// Call is the tool call waiting for a person.
	Call   kit.ToolCall `json:"call"`
	Digest string       `json:"digest"` // of the exact call being approved
	Status Status       `json:"status"`
	// Note and Reviewer record the decision.
	Note     string `json:"note,omitempty"`
	Reviewer string `json:"reviewer,omitempty"`
	Version  int    `json:"version"` // optimistic lock
}

// Digest binds an approval to one tool name and one set of arguments.
func Digest(c kit.ToolCall) string {
	h := sha256.Sum256(append([]byte(c.Name+"\x00"), c.Args...))
	return hex.EncodeToString(h[:])
}

var (
	ErrNotFound = errors.New("run not found")
	ErrConflict = errors.New("run was changed by someone else")
	ErrState    = errors.New("run is not in a state that allows this")
	ErrTampered = errors.New("arguments differ from what was approved")
)
