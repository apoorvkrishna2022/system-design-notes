package main

import (
	"context"
	"strconv"
	"sync"
)

// Request and Reply are what travels over the two queues.
type Request struct {
	CorrelationID string
	SKU           string
}

type Reply struct {
	CorrelationID string
	SKU           string
	Stock         int
}

// Client multiplexes many callers over one shared reply queue.
type Client struct {
	requests chan<- Request
	mu       sync.Mutex
	pending  map[string]chan Reply // correlation ID -> the waiting caller
	next     int
	orphans  int
}

// NewClient starts one dispatcher that routes replies until `replies` is closed.
func NewClient(requests chan<- Request, replies <-chan Reply) (*Client, <-chan struct{}) {
	c := &Client{requests: requests, pending: map[string]chan Reply{}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for r := range replies {
			c.mu.Lock()
			ch, ok := c.pending[r.CorrelationID]
			delete(c.pending, r.CorrelationID)
			if !ok {
				c.orphans++ // the caller already gave up
			}
			c.mu.Unlock()
			if ok {
				ch <- r // buffered, never blocks the dispatcher
			}
		}
	}()
	return c, done
}

// Call sends a request and waits for the reply carrying the same ID.
func (c *Client) Call(ctx context.Context, sku string) (Reply, error) {
	ch := make(chan Reply, 1)
	c.mu.Lock()
	c.next++
	id := "req-" + strconv.Itoa(c.next)
	c.pending[id] = ch // register BEFORE sending, or a fast reply is lost
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()

	select {
	case c.requests <- Request{id, sku}:
	case <-ctx.Done():
		return Reply{}, ctx.Err()
	}
	select {
	case r := <-ch:
		return r, nil
	case <-ctx.Done():
		return Reply{}, ctx.Err()
	}
}

// Orphans counts replies that nobody was waiting for.
func (c *Client) Orphans() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.orphans
}
