// Package dnscache caches name lookups. A real lookup costs tens of
// milliseconds and a crawler asks for the same hosts thousands of times.
package dnscache

import (
	"sync"
	"time"
)

type Resolver interface {
	Resolve(host string) (ip string, err error)
}

type entry struct {
	ip      string
	expires time.Time
}

// Cache is itself a Resolver, so callers cannot tell whether caching is on.
type Cache struct {
	mu       sync.Mutex
	upstream Resolver
	ttl      time.Duration
	entries  map[string]entry
}

func New(upstream Resolver, ttl time.Duration) *Cache {
	return &Cache{upstream: upstream, ttl: ttl, entries: map[string]entry{}}
}

func (c *Cache) Resolve(host string) (string, error) {
	c.mu.Lock()
	e, ok := c.entries[host]
	c.mu.Unlock()
	if ok && time.Now().Before(e.expires) {
		return e.ip, nil
	}
	ip, err := c.upstream.Resolve(host) // no lock held during the slow call
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[host] = entry{ip, time.Now().Add(c.ttl)}
	return ip, nil
}
