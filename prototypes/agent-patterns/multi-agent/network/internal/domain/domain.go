// Package domain describes messages between peers.
package domain

// Message goes from one peer to another. Hops counts how long the chain of
// replies that produced it is.
type Message struct {
	From, To, Text string
	Hops           int
}
