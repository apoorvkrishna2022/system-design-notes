package main

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// Registry is the phone book. Entries are leases: an instance that stops sending
// heartbeats disappears, even if it crashed without saying goodbye.
type Registry struct {
	mu   sync.Mutex
	ttl  time.Duration
	now  func() time.Time
	svcs map[string]map[string]time.Time // service -> address -> expiry
}

func NewRegistry(ttl time.Duration, now func() time.Time) *Registry {
	return &Registry{ttl: ttl, now: now, svcs: map[string]map[string]time.Time{}}
}

// Heartbeat both registers and renews.
func (r *Registry) Heartbeat(svc, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.svcs[svc] == nil {
		r.svcs[svc] = map[string]time.Time{}
	}
	r.svcs[svc][addr] = r.now().Add(r.ttl)
}

func (r *Registry) Deregister(svc, addr string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.svcs[svc], addr)
}

func (r *Registry) Lookup(svc string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for addr, exp := range r.svcs[svc] {
		if r.now().Before(exp) {
			out = append(out, addr)
		} else {
			delete(r.svcs[svc], addr)
		}
	}
	slices.Sort(out)
	return out
}

var ErrNoInstance = errors.New("no healthy instance")

// Client does client-side discovery and round-robin balancing. Until the lease
// of a dead instance expires the registry still lists it, so the client also
// tries the next one.
type Client struct {
	Registry *Registry
	Dial     func(addr string) error
	mu       sync.Mutex
	next     int
}

func (c *Client) Call(svc string) (string, error) {
	addrs := c.Registry.Lookup(svc)
	// Take a starting point once: if each attempt read the shared counter,
	// concurrent calls could make this one retry the same dead instance.
	c.mu.Lock()
	start := c.next
	c.next++
	c.mu.Unlock()
	for i := range addrs {
		addr := addrs[(start+i)%len(addrs)]
		if c.Dial(addr) == nil {
			return addr, nil
		}
	}
	return "", ErrNoInstance
}
