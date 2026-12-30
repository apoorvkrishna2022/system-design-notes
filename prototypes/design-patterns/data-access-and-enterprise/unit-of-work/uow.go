package main

import (
	"errors"
	"slices"
)

var ErrMissing = errors.New("no such row")

type tracked struct {
	value, version         int
	isNew, dirty, isDelete bool
}

// UnitOfWork records what a business operation reads and changes, then writes
// everything in one Commit. Not safe for concurrent use: one per request.
type UnitOfWork struct {
	store *Store
	seen  map[string]*tracked
}

func NewUnitOfWork(s *Store) *UnitOfWork {
	return &UnitOfWork{store: s, seen: map[string]*tracked{}}
}

// Get returns the value as this unit of work currently sees it.
func (u *UnitOfWork) Get(key string) (int, error) {
	if t, ok := u.seen[key]; ok {
		if t.isDelete {
			return 0, ErrMissing
		}
		return t.value, nil
	}
	r, ok := u.store.Get(key)
	if !ok {
		return 0, ErrMissing
	}
	u.seen[key] = &tracked{value: r.Value, version: r.Version}
	return r.Value, nil
}

func (u *UnitOfWork) Insert(key string, v int) {
	if t, ok := u.seen[key]; ok && t.isDelete { // re-insert: it is an update
		t.value, t.dirty, t.isDelete = v, true, false
		return
	}
	u.seen[key] = &tracked{value: v, isNew: true}
}

// Update changes a row that was read first, so its version is known.
func (u *UnitOfWork) Update(key string, v int) error {
	if _, err := u.Get(key); err != nil {
		return err
	}
	t := u.seen[key]
	t.value, t.dirty = v, true
	return nil
}

func (u *UnitOfWork) Delete(key string) error {
	if _, err := u.Get(key); err != nil {
		return err
	}
	if u.seen[key].isNew {
		delete(u.seen, key) // never reached the store, nothing to delete
	} else {
		u.seen[key].isDelete = true
	}
	return nil
}

// Commit sends only new, changed and deleted rows, in key order.
func (u *UnitOfWork) Commit() (written int, err error) {
	var changes []Change
	for k, t := range u.seen {
		if t.isNew || t.dirty || t.isDelete {
			changes = append(changes, Change{Key: k, Value: t.value, Expect: t.version, Delete: t.isDelete})
		}
	}
	slices.SortFunc(changes, func(a, b Change) int {
		if a.Key < b.Key {
			return -1
		}
		return 1
	})
	if err := u.store.Apply(changes); err != nil {
		return 0, err
	}
	u.seen = map[string]*tracked{}
	return len(changes), nil
}
