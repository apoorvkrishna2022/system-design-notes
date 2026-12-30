package main

import (
	"maps"
	"sync"
)

// Counter keeps view counts in memory and writes them to the database later,
// merging many increments of one key into a single write.
type Counter struct {
	mu      sync.Mutex
	pending map[string]int
	flushMu sync.Mutex
	// save adds the deltas to the database; it must be all-or-nothing.
	save func(deltas map[string]int) error
}

func NewCounter(save func(map[string]int) error) *Counter {
	return &Counter{pending: map[string]int{}, save: save}
}

// Incr is acknowledged immediately: nothing is durable yet.
func (c *Counter) Incr(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pending[key]++
}

// Flush writes the dirty set. Production calls it from a ticker, when the set
// grows too large, and once more at shutdown.
func (c *Counter) Flush() error {
	c.flushMu.Lock()
	defer c.flushMu.Unlock()

	c.mu.Lock()
	batch := c.pending
	c.pending = map[string]int{} // new increments go here while we write
	c.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	err := c.save(maps.Clone(batch))
	if err != nil { // merge back so nothing is dropped
		c.mu.Lock()
		defer c.mu.Unlock()
		for k, n := range batch {
			c.pending[k] += n
		}
	}
	return err
}
