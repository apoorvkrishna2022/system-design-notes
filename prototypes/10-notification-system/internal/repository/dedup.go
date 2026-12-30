package repository

import (
	"sync"
	"time"

	"prototypes/10-notification-system/internal/lru"
)

// DedupRepository remembers which event ids have been accepted.
type DedupRepository interface {
	// Claim returns true to exactly one caller per event id.
	Claim(eventID string) bool
	// Release undoes a claim when processing failed, so a retry can succeed.
	Release(eventID string)
}

// AtomicDedup checks and records under one lock (Redis: SET key v NX EX ttl).
type AtomicDedup struct{ cache *lru.LRU }

// NewAtomicDedup remembers up to capacity ids for ttl.
func NewAtomicDedup(capacity int, ttl time.Duration) *AtomicDedup {
	return &AtomicDedup{lru.NewLRU(capacity, ttl, time.Now)}
}

func (d *AtomicDedup) Claim(id string) bool { return d.cache.SetIfAbsent(id, true) }
func (d *AtomicDedup) Release(id string)    { d.cache.Delete(id) }

// NaiveDedup is the BAD design: "have I seen it?" and "remember it" are two
// separate steps, so concurrent copies all pass the check before any of them
// records the id. Gap widens the window the way a slow database call would.
type NaiveDedup struct {
	Gap  func()
	mu   sync.Mutex
	seen map[string]bool
}

func (d *NaiveDedup) Claim(id string) bool {
	d.mu.Lock()
	already := d.seen[id]
	d.mu.Unlock()
	if d.Gap != nil {
		d.Gap()
	}
	if already {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.seen == nil {
		d.seen = map[string]bool{}
	}
	d.seen[id] = true
	return true
}

func (d *NaiveDedup) Release(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.seen, id)
}
