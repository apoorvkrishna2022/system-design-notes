package main

import (
	"errors"
	"sync"
)

type Backend struct {
	Name  string
	Probe func() error // active check, e.g. GET /readyz

	healthy      bool
	fails, passs int
}

// Balancer does round-robin over healthy backends. Fall and Rise require
// several consecutive results, so one dropped packet does not flap a server.
type Balancer struct {
	mu         sync.Mutex
	backends   []*Backend
	next       int
	Fall, Rise int
}

func NewBalancer(fall, rise int, backends ...*Backend) *Balancer {
	for _, b := range backends {
		b.healthy = true
	}
	return &Balancer{backends: backends, Fall: fall, Rise: rise}
}

// CheckOnce probes every backend. Production runs this on a time.Ticker.
func (lb *Balancer) CheckOnce() {
	for _, b := range lb.backends {
		err := b.Probe() // outside the lock: a slow probe must not stop routing
		lb.mu.Lock()
		if err != nil {
			b.fails, b.passs = b.fails+1, 0
			if b.fails >= lb.Fall {
				b.healthy = false
			}
		} else {
			b.passs, b.fails = b.passs+1, 0
			if b.passs >= lb.Rise {
				b.healthy = true
			}
		}
		lb.mu.Unlock()
	}
}

// Pick returns the next healthy backend. If none is healthy it "fails open"
// and uses them all: probably the check is wrong, and trying beats refusing.
func (lb *Balancer) Pick() (*Backend, error) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	n := len(lb.backends)
	if n == 0 {
		return nil, errors.New("no backends")
	}
	for range n {
		b := lb.backends[lb.next%n]
		lb.next++
		if b.healthy {
			return b, nil
		}
	}
	b := lb.backends[lb.next%n]
	lb.next++
	return b, nil
}
