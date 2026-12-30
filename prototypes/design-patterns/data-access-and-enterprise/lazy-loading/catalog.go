package main

import (
	"fmt"
	"sync/atomic"
)

// ReviewDB stands in for a reviews table and counts round trips.
type ReviewDB struct{ Queries, Rows atomic.Int64 }

func (d *ReviewDB) ByProduct(id int) ([]string, error) {
	d.Queries.Add(1)
	d.Rows.Add(50)
	out := make([]string, 50)
	for i := range out {
		out[i] = fmt.Sprintf("review %d of product %d", i, id)
	}
	return out, nil
}

// ByProducts is the batch form: WHERE product_id IN (...).
func (d *ReviewDB) ByProducts(ids []int) (map[int][]string, error) {
	d.Queries.Add(1)
	out := map[int][]string{}
	for _, id := range ids {
		d.Rows.Add(50)
		for i := range 50 {
			out[id] = append(out[id], fmt.Sprintf("review %d of product %d", i, id))
		}
	}
	return out, nil
}

type Product struct {
	ID      int
	Reviews *Lazy[[]string]
}

func ListProducts(db *ReviewDB, n int) []Product {
	ps := make([]Product, n)
	for i := range ps {
		ps[i] = Product{ID: i, Reviews: NewLazy(func() ([]string, error) { return db.ByProduct(i) })}
	}
	return ps
}
