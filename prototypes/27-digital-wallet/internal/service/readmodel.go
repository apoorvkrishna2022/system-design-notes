package service

// CQRS: one writer owns the state machine; any number of read models consume
// the same events and build whatever view they need. Readers lag a little
// (eventual consistency). Instead of making clients poll, the read side pushes
// "your transaction is applied" to whoever is waiting.

import (
	"slices"
	"sync"
	"time"

	"prototypes/27-digital-wallet/internal/domain"
)

// ReadModel is an asynchronous follower of the event stream.
type ReadModel struct {
	mu      sync.Mutex
	state   *domain.State
	history map[string][]domain.Event // a view the write side does not keep
	waiters map[string][]chan struct{}
	in      chan domain.Event // stands for a Kafka topic
	done    chan struct{}
}

// NewReadModel starts a follower that takes delay to apply each event.
func NewReadModel(delay time.Duration) *ReadModel {
	r := &ReadModel{state: domain.NewState(), history: map[string][]domain.Event{},
		waiters: map[string][]chan struct{}{}, in: make(chan domain.Event, 1024), done: make(chan struct{})}
	go func() {
		defer close(r.done)
		for e := range r.in {
			time.Sleep(delay)
			r.apply(e)
		}
	}()
	return r
}

func (r *ReadModel) apply(e domain.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.Apply(e)
	r.history[e.To] = append(r.history[e.To], e)
	if e.From != "" {
		r.history[e.From] = append(r.history[e.From], e)
	}
	for _, ch := range r.waiters[e.TxID] {
		close(ch)
	}
	delete(r.waiters, e.TxID)
}

// Wait returns a channel closed once tx is visible here (the push path).
func (r *ReadModel) Wait(tx string) <-chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch := make(chan struct{})
	if _, ok := r.state.Seen[tx]; ok {
		close(ch)
	} else {
		r.waiters[tx] = append(r.waiters[tx], ch)
	}
	return ch
}

// Query returns the balance, how far this view has got, and the statement.
func (r *ReadModel) Query(account string) (balance int64, seq uint64, statement []domain.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.state.Balances[account], r.state.Seq, slices.Clone(r.history[account])
}

// Close drains the stream and stops. The ledger must not execute afterwards.
func (r *ReadModel) Close() {
	close(r.in)
	<-r.done
}
