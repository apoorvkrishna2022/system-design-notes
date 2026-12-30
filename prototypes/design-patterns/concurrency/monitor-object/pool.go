package main

import (
	"errors"
	"sync"
)

var (
	ErrShutdown = errors.New("pool shut down")
	ErrNotOwned = errors.New("connection not checked out")
)

type Conn struct{ ID int }

// ConnPool is a monitor object: all state is private, every method takes the
// one lock, and callers that cannot proceed sleep on a condition variable
// ("guarded suspension"). Callers never see or manage the lock.
type ConnPool struct {
	mu     sync.Mutex
	free   *sync.Cond
	idle   []*Conn
	out    map[*Conn]bool
	closed bool
}

func NewConnPool(size int) *ConnPool {
	p := &ConnPool{out: map[*Conn]bool{}}
	p.free = sync.NewCond(&p.mu)
	for i := range size {
		p.idle = append(p.idle, &Conn{ID: i + 1})
	}
	return p
}

// Get waits until the guard "a connection is idle" holds.
func (p *ConnPool) Get() (*Conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for len(p.idle) == 0 && !p.closed { // for, not if: state may change before we run
		p.free.Wait() // releases mu while asleep, re-takes it on wake
	}
	if p.closed {
		return nil, ErrShutdown
	}
	c := p.idle[len(p.idle)-1]
	p.idle = p.idle[:len(p.idle)-1]
	p.out[c] = true
	return c, nil
}

// Put returns a connection. Checking ownership stops a double Put from handing
// one connection to two callers.
func (p *ConnPool) Put(c *Conn) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.out[c] {
		return ErrNotOwned
	}
	delete(p.out, c)
	p.idle = append(p.idle, c)
	p.free.Signal()
	return nil
}

func (p *ConnPool) Shutdown() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	p.free.Broadcast()
}
