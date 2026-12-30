package main

import (
	"errors"
	"fmt"
	"slices"
)

// Wallets is the "receiver": it does the real work and knows nothing of commands.
type Wallets struct{ Balance map[string]int }

var ErrFunds = errors.New("insufficient funds")

// Command is an operation turned into a value: it can be stored, logged,
// replayed and reversed.
type Command interface {
	Execute(*Wallets) error
	Undo(*Wallets) error
	String() string
}

// Debit takes money out of one wallet.
type Debit struct {
	Account string
	Amount  int
}

// Credit puts money into an existing wallet.
type Credit struct {
	Account string
	Amount  int
}

func (d Debit) Execute(w *Wallets) error {
	if w.Balance[d.Account] < d.Amount {
		return ErrFunds
	}
	w.Balance[d.Account] -= d.Amount
	return nil
}
func (d Debit) Undo(w *Wallets) error { w.Balance[d.Account] += d.Amount; return nil }
func (d Debit) String() string        { return fmt.Sprintf("debit %s %d", d.Account, d.Amount) }

func (c Credit) Execute(w *Wallets) error {
	if _, ok := w.Balance[c.Account]; !ok {
		return fmt.Errorf("no such account %q", c.Account)
	}
	w.Balance[c.Account] += c.Amount
	return nil
}
func (c Credit) Undo(w *Wallets) error { w.Balance[c.Account] -= c.Amount; return nil }
func (c Credit) String() string        { return fmt.Sprintf("credit %s %d", c.Account, c.Amount) }

// Batch is a composite command: all steps happen, or none do.
type Batch []Command

func (b Batch) Execute(w *Wallets) error {
	for i, c := range b {
		if err := c.Execute(w); err != nil {
			// Compensate in reverse order: later steps may depend on earlier ones.
			return errors.Join(fmt.Errorf("%s: %w", c, err), b[:i].Undo(w))
		}
	}
	return nil
}

func (b Batch) Undo(w *Wallets) error {
	var errs []error
	for _, c := range slices.Backward(b) {
		errs = append(errs, c.Undo(w))
	}
	return errors.Join(errs...)
}
func (b Batch) String() string { return fmt.Sprint([]Command(b)) }

// Invoker runs commands and keeps the journal of those that succeeded.
type Invoker struct {
	W       *Wallets
	Journal []Command
}

func (in *Invoker) Do(c Command) error {
	if err := c.Execute(in.W); err != nil {
		return err
	}
	in.Journal = append(in.Journal, c)
	return nil
}

// UndoLast reverses the most recent successful command.
func (in *Invoker) UndoLast() error {
	n := len(in.Journal)
	if n == 0 {
		return errors.New("nothing to undo")
	}
	if err := in.Journal[n-1].Undo(in.W); err != nil {
		return err
	}
	in.Journal = in.Journal[:n-1]
	return nil
}

// Replay rebuilds state from a starting snapshot and the journal.
func Replay(start *Wallets, journal []Command) error {
	for _, c := range journal {
		if err := c.Execute(start); err != nil {
			return err
		}
	}
	return nil
}

// Transfer is just data describing two steps.
func Transfer(from, to string, amt int) Command {
	return Batch{Debit{from, amt}, Credit{to, amt}}
}
