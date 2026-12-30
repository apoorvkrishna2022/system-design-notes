package main

import (
	"errors"
	"sort"
	"sync"
)

type OrderPlaced struct {
	ID, Customer string
	Paise        int
}

var ErrInvalid = errors.New("invalid order")

// WriteModel is normalised and guards invariants. It answers no dashboards.
type WriteModel struct {
	mu      sync.Mutex
	orders  map[string]OrderPlaced
	changes []OrderPlaced // stands in for the message stream to read models
}

func NewWriteModel() *WriteModel { return &WriteModel{orders: map[string]OrderPlaced{}} }

// PlaceOrder is a command: it changes state and returns only success/failure.
func (w *WriteModel) PlaceOrder(c OrderPlaced) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, dup := w.orders[c.ID]; dup || c.Paise <= 0 {
		return ErrInvalid
	}
	w.orders[c.ID] = c
	w.changes = append(w.changes, c)
	return nil
}

func (w *WriteModel) Since(offset int) []OrderPlaced {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]OrderPlaced(nil), w.changes[offset:]...)
}

type CustomerTotal struct {
	Customer      string
	Orders, Paise int
}

// ReadModel is denormalised: shaped exactly like the screen that reads it.
type ReadModel struct {
	mu     sync.RWMutex
	totals map[string]CustomerTotal
	offset int
}

func NewReadModel() *ReadModel { return &ReadModel{totals: map[string]CustomerTotal{}} }

// Sync applies changes not yet seen. It runs asynchronously in production, so
// the read side lags the write side.
func (r *ReadModel) Sync(w *WriteModel) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	events := w.Since(r.offset)
	for _, e := range events {
		t := r.totals[e.Customer]
		t.Customer = e.Customer
		t.Orders++
		t.Paise += e.Paise
		r.totals[e.Customer] = t
	}
	r.offset += len(events)
	return len(events)
}

// TopCustomers is a query: no side effects.
func (r *ReadModel) TopCustomers(n int) []CustomerTotal {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []CustomerTotal
	for _, t := range r.totals {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Paise != out[j].Paise {
			return out[i].Paise > out[j].Paise
		}
		return out[i].Customer < out[j].Customer
	})
	return out[:min(n, len(out))]
}
