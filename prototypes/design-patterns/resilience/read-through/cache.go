package main

import (
	"errors"
	"sync"
	"time"
)

var ErrNotFound = errors.New("not found")

type entry struct {
	val     string
	missing bool // negative entry: "we know it does not exist"
	expires time.Time
}

// Cache owns the loading: callers never see the database.
type Cache struct {
	mu          sync.Mutex
	m           map[string]entry
	load        func(key string) (string, error)
	TTL, NegTTL time.Duration
}

func New(load func(string) (string, error), ttl, negTTL time.Duration) *Cache {
	return &Cache{m: map[string]entry{}, load: load, TTL: ttl, NegTTL: negTTL}
}

// Get returns the cached value or loads it. "Not found" is cached briefly so
// that lookups of absent keys do not all reach the database. Other errors are
// never cached: they may be gone on the next try.
func (c *Cache) Get(key string) (string, error) {
	c.mu.Lock()
	e, ok := c.m[key]
	c.mu.Unlock()
	if !ok || time.Now().After(e.expires) {
		v, err := c.load(key)
		switch {
		case err == nil:
			e = entry{val: v, expires: time.Now().Add(c.TTL)}
		case errors.Is(err, ErrNotFound) && c.NegTTL > 0:
			e = entry{missing: true, expires: time.Now().Add(c.NegTTL)}
		default:
			return "", err
		}
		c.mu.Lock()
		c.m[key] = e
		c.mu.Unlock()
	}
	if e.missing {
		return "", ErrNotFound
	}
	return e.val, nil
}
