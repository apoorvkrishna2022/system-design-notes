// Package domain holds the model's entities and rules.
package domain

import "errors"

var (
	ErrEmptyTitle = errors.New("title is required")
	ErrNotFound   = errors.New("ticket not found")
)

type Ticket struct {
	ID     int
	Title  string
	Closed bool
}
