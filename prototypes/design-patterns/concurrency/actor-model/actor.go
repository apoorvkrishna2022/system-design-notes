package main

import (
	"errors"
	"sync"
)

var (
	ErrStopped      = errors.New("actor stopped")
	ErrInsufficient = errors.New("insufficient funds")
	ErrCrashed      = errors.New("actor crashed handling the message")
)

type kind int

const (
	deposit kind = iota
	withdraw
	balance
	crash // stands for a bug in a handler
)

type message struct {
	kind  kind
	cents int64
	reply chan result // the "ask" pattern: the answer comes back as a message
}

type result struct {
	cents int64
	err   error
}

// Account is an actor: private state, a mailbox, and ONE goroutine that
// processes messages one at a time. No lock protects the balance because no
// other goroutine can reach it.
type Account struct {
	mailbox  chan message
	quit     chan struct{}
	done     chan struct{}
	once     sync.Once
	restarts int // owned by the supervisor goroutine; read after Stop
}

func SpawnAccount() *Account {
	a := &Account{mailbox: make(chan message, 64), quit: make(chan struct{}), done: make(chan struct{})}
	journal := int64(0) // stands for durable storage the actor recovers from
	go func() {
		defer close(a.done)
		// Supervisor: if the actor crashes, start it again from the journal.
		for !a.run(&journal) {
			a.restarts++
		}
	}()
	return a
}

// run is the actor's receive loop. It returns false if it crashed.
func (a *Account) run(journal *int64) (stopped bool) {
	cents := *journal // state rebuilt on every (re)start
	var current message
	defer func() {
		if recover() != nil {
			current.reply <- result{err: ErrCrashed}
		}
	}()
	for {
		select {
		case <-a.quit:
			return true
		case current = <-a.mailbox:
		}
		var err error
		switch current.kind {
		case deposit:
			cents += current.cents
		case withdraw:
			if cents < current.cents {
				err = ErrInsufficient
			} else {
				cents -= current.cents
			}
		case crash:
			panic("handler bug")
		}
		*journal = cents
		current.reply <- result{cents, err}
	}
}

func (a *Account) ask(k kind, cents int64) (int64, error) {
	m := message{kind: k, cents: cents, reply: make(chan result, 1)}
	select {
	case <-a.quit:
		return 0, ErrStopped
	default:
	}
	select {
	case a.mailbox <- m:
	case <-a.quit:
		return 0, ErrStopped
	}
	select {
	case r := <-m.reply:
		return r.cents, r.err
	case <-a.done:
		select { // the reply may have been sent just before stopping
		case r := <-m.reply:
			return r.cents, r.err
		default:
			return 0, ErrStopped
		}
	}
}

func (a *Account) Deposit(c int64) (int64, error)  { return a.ask(deposit, c) }
func (a *Account) Withdraw(c int64) (int64, error) { return a.ask(withdraw, c) }
func (a *Account) Balance() (int64, error)         { return a.ask(balance, 0) }

// Stop ends the actor and waits for its goroutine. Queued messages are
// abandoned and their senders get ErrStopped.
func (a *Account) Stop() {
	a.once.Do(func() { close(a.quit) })
	<-a.done
}
