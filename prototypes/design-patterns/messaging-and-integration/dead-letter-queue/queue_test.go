package main

import (
	"errors"
	"testing"
)

func TestPoisonMovesAsideAndOthersProceed(t *testing.T) {
	q := &Queue{MaxReceives: 3}
	q.Send(Message{ID: "poison"})
	q.Send(Message{ID: "good"})
	calls := map[string]int{}
	h := func(m Message) error {
		calls[m.ID]++
		if m.ID == "poison" {
			return errors.New("boom")
		}
		return nil
	}
	for q.Process(h) {
	}
	if calls["poison"] != 3 || calls["good"] != 1 || len(q.DeadLetters) != 1 {
		t.Fatalf("calls=%v dead=%d", calls, len(q.DeadLetters))
	}
	if q.Redrive() != 1 || q.Len() != 1 || len(q.DeadLetters) != 0 {
		t.Fatal("redrive must move the message back")
	}
}

func TestPermanentErrorSkipsRetries(t *testing.T) {
	q := &Queue{MaxReceives: 5}
	q.Send(Message{ID: "x", Body: "junk"})
	l := &Ledger{}
	for q.Process(l.Apply) {
	}
	if len(q.DeadLetters) != 1 || q.DeadLetters[0].Receives != 1 {
		t.Fatalf("%+v", q.DeadLetters)
	}
}
