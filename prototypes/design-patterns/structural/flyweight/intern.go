package main

import (
	"strings"
	"sync"
)

// Client is the INTRINSIC state: identical for millions of requests and never
// modified after creation, so it is safe to share.
type Client struct {
	UserAgent, OS, Region string
}

// EventFat is the naive record: it carries its own copy of everything.
type EventFat struct {
	Client
	Status, Bytes int32 // EXTRINSIC state: unique per request
}

// Event points at a shared Client instead.
type Event struct {
	Client        *Client
	Status, Bytes int32
}

// Factory returns one *Client per distinct value. It is the heart of the
// pattern: callers must go through it or nothing is shared.
type Factory struct {
	mu   sync.RWMutex
	pool map[Client]*Client
}

func NewFactory() *Factory { return &Factory{pool: map[Client]*Client{}} }

// Get may be handed strings that are slices of a large log line; it clones them
// before storing, so the pool does not keep whole lines alive.
func (f *Factory) Get(ua, os, region string) *Client {
	k := Client{ua, os, region}
	f.mu.RLock()
	c := f.pool[k]
	f.mu.RUnlock()
	if c != nil {
		return c
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if c = f.pool[k]; c != nil { // another goroutine won the race
		return c
	}
	k = Client{strings.Clone(ua), strings.Clone(os), strings.Clone(region)}
	c = &k
	f.pool[k] = c
	return c
}

// Len is the number of distinct shared objects.
func (f *Factory) Len() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.pool)
}
