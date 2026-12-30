package main

import (
	"fmt"
	"sync"
)

// state says what each operation means in one status. A method returns the
// next state, or an error if the operation is illegal there.
type state interface {
	name() string
	confirm(*Payment) (state, error)
	capture(*Payment) (state, error)
	cancel(*Payment) (state, error)
	refund(*Payment) (state, error)
}

// illegal rejects everything. Concrete states embed it and override only what
// is allowed, so anything not mentioned is refused by default.
type illegal struct{ in string }

func (s illegal) reject(op string) (state, error) {
	return nil, fmt.Errorf("cannot %s a %s payment", op, s.in)
}
func (s illegal) name() string                    { return s.in }
func (s illegal) confirm(*Payment) (state, error) { return s.reject("confirm") }
func (s illegal) capture(*Payment) (state, error) { return s.reject("capture") }
func (s illegal) cancel(*Payment) (state, error)  { return s.reject("cancel") }
func (s illegal) refund(*Payment) (state, error)  { return s.reject("refund") }

type (
	created    struct{ illegal }
	authorized struct{ illegal }
	captured   struct{ illegal }
	canceled   struct{ illegal }
	refunded   struct{ illegal }
)

var (
	stCreated    = created{illegal{"created"}}
	stAuthorized = authorized{illegal{"authorized"}}
	stCaptured   = captured{illegal{"captured"}}
	stCanceled   = canceled{illegal{"canceled"}} // terminal: overrides nothing
	stRefunded   = refunded{illegal{"refunded"}} // terminal
)

func (created) confirm(*Payment) (state, error) { return stAuthorized, nil }
func (created) cancel(*Payment) (state, error)  { return stCanceled, nil }

func (authorized) capture(p *Payment) (state, error) {
	p.moved += p.Amount // side effects belong to the transition
	return stCaptured, nil
}
func (authorized) cancel(*Payment) (state, error) { return stCanceled, nil }

func (captured) refund(p *Payment) (state, error) {
	p.moved -= p.Amount
	return stRefunded, nil
}

// Payment is the context: it forwards every operation to its current state.
type Payment struct {
	mu     sync.Mutex
	st     state
	Amount int
	moved  int // cents actually taken from the customer
}

func NewPayment(cents int) *Payment { return &Payment{st: stCreated, Amount: cents} }

// apply makes check-and-transition atomic; two captures cannot both pass.
func (p *Payment) apply(op func(state, *Payment) (state, error)) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	next, err := op(p.st, p)
	if err == nil {
		p.st = next
	}
	return err
}

func (p *Payment) Confirm() error { return p.apply(state.confirm) }
func (p *Payment) Capture() error { return p.apply(state.capture) }
func (p *Payment) Cancel() error  { return p.apply(state.cancel) }
func (p *Payment) Refund() error  { return p.apply(state.refund) }

func (p *Payment) Status() (string, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.st.name(), p.moved
}
