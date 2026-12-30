package main

import (
	"sync"
	"time"
)

type entry struct {
	val          string
	freshUntil   time.Time
	staleUntil   time.Time
	isRefreshing bool
}

// Cache implements stale-while-revalidate: after Fresh an entry is still
// served, while one background goroutine reloads it. Only after Fresh+Stale
// does a caller have to wait.
type Cache struct {
	mu           sync.Mutex
	m            map[string]*entry
	load         func(string) (string, error)
	Fresh, Stale time.Duration
}

func New(load func(string) (string, error), fresh, stale time.Duration) *Cache {
	return &Cache{m: map[string]*entry{}, load: load, Fresh: fresh, Stale: stale}
}

func (c *Cache) Get(k string) (string, error) {
	c.mu.Lock()
	now := time.Now()
	if e := c.m[k]; e != nil && now.Before(e.staleUntil) {
		if now.After(e.freshUntil) && !e.isRefreshing {
			e.isRefreshing = true
			go c.refresh(k)
		}
		v := e.val
		c.mu.Unlock()
		return v, nil
	}
	c.mu.Unlock()
	return c.refresh(k) // cold or too old: blocking load
}

func (c *Cache) refresh(k string) (string, error) {
	v, err := c.load(k)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		if e := c.m[k]; e != nil {
			e.isRefreshing = false // keep serving stale; try again later
		}
		return "", err
	}
	now := time.Now()
	c.m[k] = &entry{val: v, freshUntil: now.Add(c.Fresh), staleUntil: now.Add(c.Fresh + c.Stale)}
	return v, nil
}
