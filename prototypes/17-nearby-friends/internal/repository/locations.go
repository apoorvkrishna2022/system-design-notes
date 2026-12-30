package repository

import (
	"prototypes/17-nearby-friends/internal/domain"
	"sync"
	"time"
)

type expiry struct {
	at   time.Time
	user string
}

type cached struct {
	loc     domain.Loc
	expires time.Time
}

// TTLLocations stands for a Redis cluster holding only the LATEST position of
// each active user, with a TTL: a user who stops reporting vanishes by
// themselves. A min-heap ordered by expiry time finds dead entries without
// scanning the whole map.
type TTLLocations struct {
	mu    sync.Mutex
	now   func() time.Time
	ttl   time.Duration
	m     map[string]cached
	queue []expiry // binary min-heap on .at
}

func NewTTLLocations(now func() time.Time, ttl time.Duration) *TTLLocations {
	return &TTLLocations{now: now, ttl: ttl, m: map[string]cached{}}
}

func (c *TTLLocations) push(e expiry) {
	c.queue = append(c.queue, e)
	for i := len(c.queue) - 1; i > 0; {
		p := (i - 1) / 2
		if !c.queue[i].at.Before(c.queue[p].at) {
			break
		}
		c.queue[i], c.queue[p] = c.queue[p], c.queue[i]
		i = p
	}
}

func (c *TTLLocations) pop() {
	last := len(c.queue) - 1
	c.queue[0] = c.queue[last]
	c.queue = c.queue[:last]
	for i := 0; ; {
		k := 2*i + 1
		if k >= len(c.queue) {
			return
		}
		if k+1 < len(c.queue) && c.queue[k+1].at.Before(c.queue[k].at) {
			k++
		}
		if !c.queue[k].at.Before(c.queue[i].at) {
			return
		}
		c.queue[i], c.queue[k] = c.queue[k], c.queue[i]
		i = k
	}
}

// sweep removes expired entries. A heap entry can be stale (the user reported
// again later), so re-check the map before deleting.
func (c *TTLLocations) sweep() {
	now := c.now()
	for len(c.queue) > 0 && !c.queue[0].at.After(now) {
		u := c.queue[0].user
		c.pop()
		if v, ok := c.m[u]; ok && !v.expires.After(now) {
			delete(c.m, u)
		}
	}
}

// Set stores the location and restarts the TTL.
func (c *TTLLocations) Set(user string, l domain.Loc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sweep()
	at := c.now().Add(c.ttl)
	c.m[user] = cached{l, at}
	c.push(expiry{at, user})
}

func (c *TTLLocations) Get(user string) (domain.Loc, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sweep()
	v, ok := c.m[user]
	return v.loc, ok
}

func (c *TTLLocations) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sweep()
	return len(c.m)
}
