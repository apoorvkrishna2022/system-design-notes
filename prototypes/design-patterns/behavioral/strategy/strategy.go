package main

import (
	"errors"
	"sync"
)

type Backend struct {
	Name   string
	Weight int
	Active int // requests in flight
}

// Strategy picks a backend. Each algorithm keeps its own private state.
type Strategy interface {
	Name() string
	Pick([]*Backend) *Backend // the slice is never empty
}

type RoundRobin struct{ n int }

func (*RoundRobin) Name() string { return "round-robin" }
func (r *RoundRobin) Pick(b []*Backend) *Backend {
	p := b[r.n%len(b)]
	r.n++
	return p
}

type LeastConnections struct{}

func (LeastConnections) Name() string { return "least-connections" }
func (LeastConnections) Pick(b []*Backend) *Backend {
	best := b[0]
	for _, x := range b[1:] {
		if x.Active < best.Active {
			best = x
		}
	}
	return best
}

// SmoothWeighted: every pick, each backend earns its weight in credit; the
// richest wins and pays back the total. This interleaves a,a,b,a,c,a,a instead
// of sending a long burst to the heaviest backend.
type SmoothWeighted struct{ credit map[*Backend]int }

func (*SmoothWeighted) Name() string { return "smooth-weighted" }
func (s *SmoothWeighted) Pick(b []*Backend) *Backend {
	if s.credit == nil {
		s.credit = map[*Backend]int{}
	}
	total, best := 0, b[0]
	for _, x := range b {
		s.credit[x] += x.Weight
		total += x.Weight
		if s.credit[x] > s.credit[best] {
			best = x
		}
	}
	s.credit[best] -= total
	return best
}

// Balancer is the context. It owns locking, so strategies stay simple.
type Balancer struct {
	mu       sync.Mutex
	backends []*Backend
	strategy Strategy
}

func NewBalancer(s Strategy, b ...*Backend) *Balancer {
	return &Balancer{backends: b, strategy: s}
}

// SetStrategy swaps the algorithm while serving.
func (lb *Balancer) SetStrategy(s Strategy) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.strategy = s
}

var ErrNoBackends = errors.New("no backends")

// Acquire picks a backend; call release when the request finishes.
func (lb *Balancer) Acquire() (b *Backend, release func(), err error) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	if len(lb.backends) == 0 {
		return nil, nil, ErrNoBackends
	}
	b = lb.strategy.Pick(lb.backends)
	b.Active++
	return b, sync.OnceFunc(func() {
		lb.mu.Lock()
		defer lb.mu.Unlock()
		b.Active--
	}), nil
}
