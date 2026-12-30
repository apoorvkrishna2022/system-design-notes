// Package domain names the three units an agent can be scored at.
//
//	step   one model decision: a tool call or a reply
//	trace  one turn: everything done to answer one user message
//	thread the whole conversation: all its traces, in order
package domain

// Order is what the support agent acts on. Amounts are in cents.
type Order struct {
	ID      string
	Total   int
	Refunds []int
}

// Refunded is the sum of all refunds.
func (o Order) Refunded() int {
	n := 0
	for _, r := range o.Refunds {
		n += r
	}
	return n
}

// Step is one tool call or the final reply of a turn.
type Step struct {
	Tool   string // empty for a reply
	Args   string
	Output string
	Failed bool
}

// Trace is one turn.
type Trace struct {
	User  string
	Steps []Step
}

// Reply is the last text the agent said in the turn.
func (t Trace) Reply() string {
	for i := len(t.Steps) - 1; i >= 0; i-- {
		if t.Steps[i].Tool == "" {
			return t.Steps[i].Output
		}
	}
	return ""
}

// Thread is one conversation.
type Thread struct {
	ID     string
	Traces []Trace
}

// Goal is what the customer wanted from the whole conversation.
type Goal struct {
	OrderID string
	Refund  int // exact total that should end up refunded
}

// Finding is one problem at one level.
type Finding struct {
	Level string // "step", "trace" or "thread"
	Where string
	Why   string
}
