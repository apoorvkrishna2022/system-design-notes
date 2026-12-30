package main

import (
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"
)

// DB stands in for a relational database: two tables of string columns. Its
// shape differs from the object graph on purpose (the "impedance mismatch").
type DB struct {
	mu     sync.RWMutex
	orders map[string]map[string]string // order_id -> columns
	lines  map[string]map[string]string // "order_id/000" -> columns
}

func NewDB() *DB {
	return &DB{orders: map[string]map[string]string{}, lines: map[string]map[string]string{}}
}

// Mapper is the only code that knows both sides.
type Mapper struct{ db *DB }

func (m Mapper) Save(o *Order) {
	m.db.mu.Lock()
	defer m.db.mu.Unlock()
	paid := "" // NULL
	if !o.PaidAt.IsZero() {
		paid = o.PaidAt.UTC().Format(time.RFC3339)
	}
	// total_cents is denormalised for reporting; the object computes it.
	m.db.orders[o.ID] = map[string]string{"paid_at_utc": paid, "total_cents": strconv.Itoa(o.Total())}
	maps.DeleteFunc(m.db.lines, func(_ string, row map[string]string) bool { return row["order_id"] == o.ID })
	for i, l := range o.Lines {
		m.db.lines[o.ID+"/"+strconv.Itoa(1000 + i)[1:]] = map[string]string{
			"order_id": o.ID, "sku": l.SKU,
			"qty": strconv.Itoa(l.Qty), "unit_price_cents": strconv.Itoa(l.PriceCents),
		}
	}
}

func (m Mapper) Find(id string) (*Order, error) {
	m.db.mu.RLock()
	defer m.db.mu.RUnlock()
	row, ok := m.db.orders[id]
	if !ok {
		return nil, ErrNotFound
	}
	o := &Order{ID: id}
	var err error
	if v := row["paid_at_utc"]; v != "" {
		if o.PaidAt, err = time.Parse(time.RFC3339, v); err != nil {
			return nil, err
		}
	}
	for _, key := range slices.Sorted(maps.Keys(m.db.lines)) {
		l := m.db.lines[key]
		if l["order_id"] != id {
			continue
		}
		qty, err := strconv.Atoi(l["qty"])
		if err != nil {
			return nil, err
		}
		price, err := strconv.Atoi(l["unit_price_cents"])
		if err != nil {
			return nil, err
		}
		o.Lines = append(o.Lines, Line{SKU: l["sku"], Qty: qty, PriceCents: price})
	}
	return o, nil
}
