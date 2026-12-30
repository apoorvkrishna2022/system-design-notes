// Package domain describes the blackboard's entries and contributors.
package domain

import "errors"

// ErrForbidden means a source tried to write a key that is not its own.
var ErrForbidden = errors.New("write not allowed")

// Source is a knowledge source. It knows the board, never the other sources.
type Source struct {
	Name, System string
	Reads        []string // it can contribute once all of these are present
	Writes       string   // the one key it may write
}

// Entry is a posted fact.
type Entry struct{ Key, Value, Author string }
