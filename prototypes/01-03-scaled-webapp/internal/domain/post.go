// Package domain holds the entities and errors of the microblog. It imports no
// other package of this project.
package domain

import "errors"

// Post is one row. LSN (log sequence number) is its position in the primary's
// write-ahead log; replicas use it to say how far they have caught up.
type Post struct {
	LSN  int
	ID   string
	User string
	Text string
}

var (
	ErrUnauthorized = errors.New("unknown or missing session")
	ErrUnavailable  = errors.New("connection refused")
)
