package main

import (
	"errors"
	"slices"
	"sync"
)

var ErrNotFound = errors.New("flag not found")

// FlagTable stands in for a feature_flags table.
type FlagTable struct {
	mu      sync.Mutex
	rows    []FlagRecord
	Queries int // how many "statements" were executed
}

type FlagRecord struct {
	Name    string
	Enabled bool
	Percent int
}

func (t *FlagTable) index(name string) int {
	return slices.IndexFunc(t.rows, func(r FlagRecord) bool { return r.Name == name })
}

// FlagGateway is a Table Data Gateway: ONE object for the whole table, holding
// every statement against it. It returns plain records and has no rules.
type FlagGateway struct{ t *FlagTable }

func (g FlagGateway) Insert(r FlagRecord) {
	g.t.mu.Lock()
	defer g.t.mu.Unlock()
	g.t.Queries++
	g.t.rows = append(g.t.rows, r)
}

func (g FlagGateway) FindAll() []FlagRecord {
	g.t.mu.Lock()
	defer g.t.mu.Unlock()
	g.t.Queries++
	return slices.Clone(g.t.rows)
}

// DisableAll is a set-based statement: one query however many rows match.
func (g FlagGateway) DisableAll() (n int) {
	g.t.mu.Lock()
	defer g.t.mu.Unlock()
	g.t.Queries++
	for i := range g.t.rows {
		if g.t.rows[i].Enabled {
			g.t.rows[i].Enabled = false
			n++
		}
	}
	return n
}

// FlagRow is a Row Data Gateway: ONE object per row, with a field per column
// and Update for that row. Add business rules here and it is an Active Record.
type FlagRow struct {
	FlagRecord
	t *FlagTable
}

func FindFlag(t *FlagTable, name string) (*FlagRow, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Queries++
	i := t.index(name)
	if i < 0 {
		return nil, ErrNotFound
	}
	return &FlagRow{FlagRecord: t.rows[i], t: t}, nil
}

func (r *FlagRow) Update() error {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	r.t.Queries++
	i := r.t.index(r.Name)
	if i < 0 {
		return ErrNotFound
	}
	r.t.rows[i] = r.FlagRecord
	return nil
}
