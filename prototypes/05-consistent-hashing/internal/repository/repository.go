// Package repository hides where data lives. The service layer only sees these
// interfaces; in production they would be memcached/Redis and MySQL/Postgres.
package repository

import "sync"

// CacheRepository is the storage of one cache node.
type CacheRepository interface {
	Get(key string) (string, bool)
	Put(key, value string)
	Len() int
}

// SourceRepository is the slow source of truth behind the cache. Every Load is
// the cost of a cache miss.
type SourceRepository interface {
	Load(key string) string
	Reads() int
}

// NewLRUCache is the CacheRepository factory used for each new node.
func NewLRUCache(capacity int) CacheRepository { return NewLRU(capacity, 0, nil) }

// Database fakes the source of truth and counts how often it is hit.
type Database struct {
	mu    sync.Mutex
	reads int
}

// NewDatabase creates an empty counter.
func NewDatabase() *Database { return &Database{} }

// Load produces the value for key.
func (d *Database) Load(key string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.reads++
	return "value-of-" + key
}

// Reads is the number of Load calls so far.
func (d *Database) Reads() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.reads
}
