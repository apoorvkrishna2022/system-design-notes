package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

type Order struct{ ID, RestaurantID string }

type OrderView struct{ OrderID, Restaurant string }

// Restaurants is a remote service; Calls counts network round trips.
type Restaurants struct {
	Names   map[string]string
	Latency time.Duration
	Down    bool
	Calls   atomic.Int64
}

func (r *Restaurants) Batch(ctx context.Context, ids []string) (map[string]string, error) {
	r.Calls.Add(1)
	select {
	case <-time.After(r.Latency):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if r.Down {
		return nil, errors.New("restaurant service unavailable")
	}
	out := map[string]string{}
	for _, id := range ids {
		out[id] = r.Names[id]
	}
	return out, nil
}

// ComposeNaive makes one call per order (the N+1 problem).
func ComposeNaive(ctx context.Context, orders []Order, r *Restaurants) []OrderView {
	var out []OrderView
	for _, o := range orders {
		out = append(out, ComposeBatched(ctx, []Order{o}, r)...)
	}
	return out
}

// ComposeBatched joins in memory with one call for all distinct ids. If the
// dependency fails it still returns the orders, marked as degraded.
func ComposeBatched(ctx context.Context, orders []Order, r *Restaurants) []OrderView {
	seen := map[string]bool{}
	var ids []string
	for _, o := range orders {
		if !seen[o.RestaurantID] {
			seen[o.RestaurantID] = true
			ids = append(ids, o.RestaurantID)
		}
	}
	names, err := r.Batch(ctx, ids)
	out := make([]OrderView, len(orders))
	for i, o := range orders {
		name := names[o.RestaurantID]
		if err != nil {
			name = "(name unavailable)"
		}
		out[i] = OrderView{o.ID, name}
	}
	return out
}

// Parallel runs independent calls concurrently: total time is the slowest call,
// not the sum.
func Parallel(fs ...func()) {
	var wg sync.WaitGroup
	for _, f := range fs {
		wg.Go(f)
	}
	wg.Wait()
}
