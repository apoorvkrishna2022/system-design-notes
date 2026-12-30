package main

import "sync"

type Sale struct {
	Product      string
	Qty, PriceP  int
	Cancellation bool // reverses an earlier sale
}

type Stat struct{ Units, Revenue int }

// SalesRepository is the source of truth. Listeners are the refresh trigger.
type SalesRepository struct {
	mu       sync.Mutex
	rows     []Sale
	onInsert []func(Sale)
}

func (r *SalesRepository) Insert(s Sale) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows = append(r.rows, s)
	for _, f := range r.onInsert {
		f(s)
	}
}

// ComputeStats answers from raw rows: cost grows with history.
func (r *SalesRepository) ComputeStats() (map[string]Stat, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]Stat{}
	for _, s := range r.rows {
		add(out, s)
	}
	return out, len(r.rows)
}

func add(m map[string]Stat, s Sale) {
	sign := 1
	if s.Cancellation {
		sign = -1
	}
	v := m[s.Product]
	v.Units += sign * s.Qty
	v.Revenue += sign * s.Qty * s.PriceP
	m[s.Product] = v
}

// View is the precomputed answer. It is disposable: it can always be rebuilt.
type View struct {
	mu    sync.RWMutex
	stats map[string]Stat
}

func (v *View) Apply(s Sale) {
	v.mu.Lock()
	defer v.mu.Unlock()
	add(v.stats, s)
}

func (v *View) Get(product string) Stat {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.stats[product]
}

// Materialize backfills and subscribes under one lock, so no insert can slip
// between the two.
func (r *SalesRepository) Materialize() *View {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := &View{stats: map[string]Stat{}}
	for _, s := range r.rows {
		v.Apply(s)
	}
	r.onInsert = append(r.onInsert, v.Apply)
	return v
}
