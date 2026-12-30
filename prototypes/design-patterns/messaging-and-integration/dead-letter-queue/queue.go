package main

import (
	"errors"
	"fmt"
)

// Message is a payment notification waiting to be applied to the ledger.
type Message struct {
	ID       string
	Body     string
	Receives int
}

// Dead is a message set aside, with enough context for a human to act.
type Dead struct {
	Message
	Reason string
}

// ErrPermanent marks failures that retrying can never fix.
var ErrPermanent = errors.New("permanent failure")

// Queue is a FIFO with a dead-letter queue attached (single consumer, so no lock).
type Queue struct {
	ready       []Message
	DeadLetters []Dead
	MaxReceives int
}

func (q *Queue) Send(m Message) { q.ready = append(q.ready, m) }

func (q *Queue) Len() int { return len(q.ready) }

// Process delivers the head message once. It reports false when the queue is empty.
func (q *Queue) Process(handle func(Message) error) bool {
	if len(q.ready) == 0 {
		return false
	}
	m := q.ready[0]
	q.ready = q.ready[1:]
	m.Receives++
	err := handle(m)
	switch {
	case err == nil:
	case errors.Is(err, ErrPermanent):
		q.DeadLetters = append(q.DeadLetters, Dead{m, err.Error()})
	case m.Receives >= q.MaxReceives:
		q.DeadLetters = append(q.DeadLetters, Dead{m, fmt.Sprintf("gave up after %d receives: %v", m.Receives, err)})
	default:
		q.ready = append(q.ready, m) // retry behind the others
	}
	return true
}

// Redrive moves dead letters back after the bug or outage has been fixed.
func (q *Queue) Redrive() int {
	n := len(q.DeadLetters)
	for _, d := range q.DeadLetters {
		d.Receives = 0
		q.ready = append(q.ready, d.Message)
	}
	q.DeadLetters = nil
	return n
}
