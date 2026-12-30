// Package domain holds classifier run data.
package domain

// Run is one classifier's raw replies, one per gold example, in order.
type Run struct {
	Name    string
	Replies []string
}
