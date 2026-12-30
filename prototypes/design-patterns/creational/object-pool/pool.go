package main

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrClosed    = errors.New("pool: closed")
	ErrNotLeased = errors.New("pool: connection not leased (double release?)")
)

// Pool lends out at most `size` connections.
//
// `slots` is a counting semaphore: holding a token is the right to hold a
// connection. A channel gives blocking with cancellation for free.
type Pool struct {
	dial  func() (*Conn, error)
	slots chan struct{}

	mu     sync.Mutex
	idle   []*Conn // LIFO keeps recently used (warm) connections busy
	leased map[*Conn]bool
	closed bool
}

func NewPool(size int, dial func() (*Conn, error)) *Pool {
	return &Pool{dial: dial, slots: make(chan struct{}, size), leased: map[*Conn]bool{}}
}

// Acquire waits for a free slot, then reuses an idle connection or dials.
func (p *Pool) Acquire(ctx context.Context) (*Conn, error) {
	select {
	case p.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err() // fail fast instead of queueing forever
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		<-p.slots
		return nil, ErrClosed
	}
	var c *Conn
	if n := len(p.idle); n > 0 {
		c, p.idle = p.idle[n-1], p.idle[:n-1]
		p.leased[c] = true
	}
	p.mu.Unlock()
	if c != nil {
		return c, nil
	}
	c, err := p.dial() // outside the lock: a slow dial must not stall others
	if err != nil {
		<-p.slots // give the slot back or the pool shrinks forever
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.leased[c] = true
	return c, nil
}

// Release returns a connection. Broken ones are destroyed and dirty ones reset.
func (p *Pool) Release(c *Conn) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.leased[c] {
		return ErrNotLeased
	}
	delete(p.leased, c)
	if c.Broken || p.closed {
		c.Close()
	} else {
		c.InTx = false // stands for ROLLBACK / session reset
		p.idle = append(p.idle, c)
	}
	<-p.slots
	return nil
}

// Close destroys idle connections now; leased ones die when released.
func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	for _, c := range p.idle {
		c.Close()
	}
	p.idle = nil
}
