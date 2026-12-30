// Dead-letter queue: one bad payment notification must not block the rest.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Ledger applies messages. acceptEUR simulates a bug that is fixed later.
type Ledger struct {
	Cents     int
	acceptEUR bool
	flaky     map[string]int // message ID -> failures still to come
}

func (l *Ledger) Apply(m Message) error {
	if l.flaky[m.ID] > 0 {
		l.flaky[m.ID]--
		return errors.New("database timeout")
	}
	amount, currency, _ := strings.Cut(m.Body, " ")
	cents, err := strconv.Atoi(amount)
	if err != nil {
		return fmt.Errorf("%w: unreadable body %q", ErrPermanent, m.Body)
	}
	if currency == "EUR" && !l.acceptEUR {
		return errors.New("unsupported currency EUR")
	}
	l.Cents += cents
	return nil
}

func incoming() []Message {
	return []Message{
		{ID: "m1", Body: "%%corrupt%%"},
		{ID: "m2", Body: "500 USD"}, // fails twice, then works
		{ID: "m3", Body: "700 EUR"}, // fails until the code is fixed
		{ID: "m4", Body: "300 USD"},
	}
}

func main() {
	fmt.Println("WITHOUT a DLQ: retry the head until it works")
	l := &Ledger{flaky: map[string]int{}}
	head, attempts := incoming()[0], 0
	for attempts < 50 && l.Apply(head) != nil {
		attempts++
	}
	fmt.Printf("  %d attempts on %s, 3 messages stuck behind it, ledger=%d\n\n", attempts, head.ID, l.Cents)

	fmt.Println("WITH a DLQ (max 3 receives)")
	l = &Ledger{flaky: map[string]int{"m2": 2}}
	q := &Queue{MaxReceives: 3}
	for _, m := range incoming() {
		q.Send(m)
	}
	handle := func(m Message) error {
		err := l.Apply(m)
		fmt.Printf("  %s receive %d: %v\n", m.ID, m.Receives, err)
		return err
	}
	for q.Process(handle) {
	}
	fmt.Printf("  ledger=%d, dead letters:\n", l.Cents)
	for _, d := range q.DeadLetters {
		fmt.Printf("    %s (%s)\n", d.ID, d.Reason)
	}

	fmt.Println("\nDeploy the EUR fix, then redrive")
	l.acceptEUR = true
	fmt.Printf("  redrove %d\n", q.Redrive())
	for q.Process(handle) {
	}
	fmt.Printf("  ledger=%d, still dead: %d (corrupt data needs a human)\n", l.Cents, len(q.DeadLetters))
}
