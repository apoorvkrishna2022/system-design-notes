// Package domain is the little shop the agent works in.
package domain

import "errors"

// Order is one customer order. It holds only comparable fields so that two
// states can be compared with ==.
type Order struct {
	ID      string
	Item    string
	Status  string // pending, shipped, cancelled
	Address string
	Total   int
}

var (
	// ErrNotFound means no such order.
	ErrNotFound = errors.New("no such order")
	// ErrNotPending means the order can no longer be changed.
	ErrNotPending = errors.New("only pending orders can be changed")
)

// Task is a request plus its ground truth: the actions a correct agent's end
// state is equivalent to, and facts it must tell the user.
type Task struct {
	Prompt   string
	Gold     []Action
	MustTell []string
}

// Action is one state change.
type Action struct {
	Kind    string // cancel or address
	OrderID string
	Value   string
}
