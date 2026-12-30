package main

import "errors"

var ErrNotFound = errors.New("customer not found")

type Customer struct {
	ID, City, Phone string
}

// DB stands in for a customers table and counts reads.
type DB struct {
	rows  map[string]Customer
	Reads int
}

func (d *DB) Load(id string) (*Customer, error) {
	d.Reads++
	c, ok := d.rows[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &c, nil // a fresh copy every time
}

func (d *DB) Store(c *Customer) { d.rows[c.ID] = *c }

// Session is the identity map: within one request, one row is one object.
// It is scoped to a request and not safe for concurrent use. A process-wide
// map would serve stale data and grow forever (that would be a cache, with
// all of a cache's invalidation problems).
type Session struct {
	db     *DB
	loaded map[string]*Customer
}

func NewSession(db *DB) *Session { return &Session{db: db, loaded: map[string]*Customer{}} }

func (s *Session) Get(id string) (*Customer, error) {
	if c, ok := s.loaded[id]; ok {
		return c, nil
	}
	c, err := s.db.Load(id)
	if err != nil {
		return nil, err
	}
	s.loaded[id] = c
	return c, nil
}

func (s *Session) Flush() {
	for _, c := range s.loaded {
		s.db.Store(c)
	}
}
