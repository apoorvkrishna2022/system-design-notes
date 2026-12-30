package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

var (
	ErrForbidden = errors.New("forbidden")
	ErrNotFound  = errors.New("report not found")
)

// Reports is the subject interface. The real store and every proxy implement
// it, so a client cannot tell which one it holds.
type Reports interface {
	Fetch(user, id string) (string, error)
}

// warehouse is the real subject: expensive to open, and it trusts its callers.
type warehouse struct{ data map[string]string }

var opened atomic.Int32 // counts expensive constructions, for the demo

func openWarehouse() (Reports, error) {
	opened.Add(1) // stands for opening pools and loading indexes
	return &warehouse{data: map[string]string{
		"sales":   "sales are up",
		"payroll": "salary table",
	}}, nil
}

func (w *warehouse) Fetch(_, id string) (string, error) {
	if v, ok := w.data[id]; ok {
		return v, nil
	}
	return "", fmt.Errorf("%q: %w", id, ErrNotFound)
}

// lazy is a VIRTUAL proxy: it builds the real subject on first use. A failed
// open is not remembered, so the next call tries again.
type lazy struct {
	open func() (Reports, error)
	mu   sync.Mutex
	real Reports
}

func (l *lazy) subject() (Reports, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.real == nil {
		r, err := l.open()
		if err != nil {
			return nil, err
		}
		l.real = r
	}
	return l.real, nil
}

func (l *lazy) Fetch(user, id string) (string, error) {
	r, err := l.subject()
	if err != nil {
		return "", err
	}
	return r.Fetch(user, id)
}

// guard is a PROTECTION proxy: it decides whether the call may happen at all.
type guard struct {
	next       Reports
	restricted map[string]string // report id -> the only user allowed
}

func (g guard) Fetch(user, id string) (string, error) {
	if owner, ok := g.restricted[id]; ok && owner != user {
		return "", ErrForbidden
	}
	return g.next.Fetch(user, id)
}
