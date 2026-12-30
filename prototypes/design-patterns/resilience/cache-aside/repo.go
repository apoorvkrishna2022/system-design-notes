package main

import "sync"

// DB is the source of truth, with a read counter to show the load on it.
type DB struct {
	mu    sync.Mutex
	rows  map[string]string
	Reads int
	// OnRead runs after a value is read and before it is returned. The demo
	// and test use it to force an unlucky interleaving.
	OnRead func()
}

func (d *DB) Read(id string) string {
	d.mu.Lock()
	v := d.rows[id]
	d.Reads++
	hook := d.OnRead
	d.mu.Unlock()
	if hook != nil {
		hook()
	}
	return v
}

func (d *DB) Write(id, v string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.rows[id] = v
}

// Products is the application code. It, not the cache, talks to the database.
type Products struct {
	db    *DB
	cache *Cache
}

// Get: look in the cache; on a miss read the database and fill the cache.
func (p *Products) Get(id string) string {
	if v, ok := p.cache.Get(id); ok {
		return v
	}
	v := p.db.Read(id)
	p.cache.Set(id, v)
	return v
}

// Update: write the database, then delete (not overwrite) the cached copy, so
// that two concurrent writers cannot leave the older value behind.
func (p *Products) Update(id, v string) {
	p.db.Write(id, v)
	p.cache.Delete(id)
}
