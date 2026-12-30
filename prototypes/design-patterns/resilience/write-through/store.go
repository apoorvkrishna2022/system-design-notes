package main

import "sync"

type DB interface {
	Save(key, val string) error
	Load(key string) (string, bool)
}

// WriteThrough updates database and cache as one step from the caller's view.
type WriteThrough struct {
	// One lock orders writers, so cache and database apply writes in the same
	// order. A real system would lock per key.
	mu    sync.RWMutex
	db    DB
	cache map[string]string
}

func New(db DB) *WriteThrough { return &WriteThrough{db: db, cache: map[string]string{}} }

// Put writes the database first. If that fails the cache is untouched, so it
// never holds data the database does not.
func (w *WriteThrough) Put(k, v string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.db.Save(k, v); err != nil {
		delete(w.cache, k) // outcome may be unknown: force a reload
		return err
	}
	w.cache[k] = v
	return nil
}

func (w *WriteThrough) Get(k string) (string, bool) {
	w.mu.RLock()
	v, ok := w.cache[k]
	w.mu.RUnlock()
	if ok {
		return v, true
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	v, ok = w.db.Load(k)
	if ok {
		w.cache[k] = v
	}
	return v, ok
}
