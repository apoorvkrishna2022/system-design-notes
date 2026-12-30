// Package domain is a subset of the A2A (Agent2Agent) 1.0 data model: agent
// card, message, task and the task state machine.
package domain

import (
	"errors"
	"slices"
	"strings"
)

// State is a task's lifecycle state, spelled as on the wire.
type State string

const (
	Submitted     State = "TASK_STATE_SUBMITTED"
	Working       State = "TASK_STATE_WORKING"
	InputRequired State = "TASK_STATE_INPUT_REQUIRED"
	Completed     State = "TASK_STATE_COMPLETED"
	Failed        State = "TASK_STATE_FAILED"
	Canceled      State = "TASK_STATE_CANCELED"
)

// next lists the legal moves. States with no entry are terminal.
var next = map[State][]State{
	Submitted:     {Working, Canceled},
	Working:       {InputRequired, Completed, Failed, Canceled},
	InputRequired: {Working, Canceled},
}

// Terminal reports whether nothing more can happen to the task.
func (s State) Terminal() bool { return len(next[s]) == 0 }

// Errors, each with its own JSON-RPC code in the transport.
var (
	ErrTaskNotFound  = errors.New("task not found")
	ErrNotCancelable = errors.New("task cannot be canceled")
	ErrUnsupported   = errors.New("operation not supported in this state")
	ErrInvalid       = errors.New("invalid parameters")
)

// Part is a piece of content. Only text parts are implemented.
type Part struct {
	Text string `json:"text"`
}

// Message is one turn between the two agents.
type Message struct {
	MessageID string `json:"messageId"`
	TaskID    string `json:"taskId,omitempty"`
	Role      string `json:"role"` // ROLE_USER or ROLE_AGENT
	Parts     []Part `json:"parts"`
}

// Text joins the message's parts.
func (m Message) Text() string {
	s := make([]string, len(m.Parts))
	for i, p := range m.Parts {
		s[i] = p.Text
	}
	return strings.Join(s, " ")
}

// Status is the current state and an optional note from the agent.
type Status struct {
	State   State    `json:"state"`
	Message *Message `json:"message,omitempty"`
}

// Artifact is a finished output.
type Artifact struct {
	ArtifactID string `json:"artifactId"`
	Parts      []Part `json:"parts"`
}

// Task is the unit of work the server tracks.
type Task struct {
	ID        string     `json:"id"`
	Status    Status     `json:"status"`
	Artifacts []Artifact `json:"artifacts,omitempty"`
	History   []Message  `json:"history,omitempty"`
}

// Move changes state if the state machine allows it.
func (t *Task) Move(to State) error {
	if !slices.Contains(next[t.Status.State], to) {
		return ErrUnsupported
	}
	t.Status = Status{State: to}
	return nil
}

// Interface is where and how the agent can be called.
type Interface struct {
	URL             string `json:"url"`
	ProtocolBinding string `json:"protocolBinding"`
	ProtocolVersion string `json:"protocolVersion"`
}

// Skill advertises something the agent can do.
type Skill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

// Card is the public self-description served at /.well-known/agent-card.json.
type Card struct {
	Name                string      `json:"name"`
	Description         string      `json:"description"`
	SupportedInterfaces []Interface `json:"supportedInterfaces"`
	Version             string      `json:"version"`
	Capabilities        struct{}    `json:"capabilities"`
	DefaultInputModes   []string    `json:"defaultInputModes"`
	DefaultOutputModes  []string    `json:"defaultOutputModes"`
	Skills              []Skill     `json:"skills"`
}
