// Package domain describes a team task and the log of what the agents did.
package domain

// Fact is a piece of information the task depends on. Value is matched in
// message text, which is how the evaluator knows what was actually passed on.
type Fact struct{ Name, Value string }

// Task is a team task with its ground truth.
type Task struct {
	Prompt string
	Facts  []Fact
}

// Kind of event.
const (
	ToolUse = "use"
	Message = "send"
	Verify  = "verify"
	Done    = "done"
	Invalid = "invalid"
)

// Event is one thing one agent did.
type Event struct {
	Turn  int
	Agent string
	Kind  string
	To    string // message recipient
	Text  string // tool argument, message body, verdict or final answer
}

// Run is one complete team execution.
type Run struct {
	Name     string
	Events   []Event
	TurnsOut bool // stopped by the turn limit
	Tokens   int
}

// Failure is one detected coordination problem, labelled with a MAST mode.
type Failure struct {
	Mode   string // for example "FM-2.4 information withholding"
	Agent  string
	Detail string
}
