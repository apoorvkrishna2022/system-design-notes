package main

import (
	"context"
	"sort"
	"sync"
	"time"
)

// Offer is a price quote from one supplier.
type Offer struct {
	Supplier string
	Cents    int
}

// Supplier stands for a remote airline or hotel API.
type Supplier struct {
	Name    string
	Cents   int
	Latency time.Duration
}

func (s Supplier) Quote(ctx context.Context) (Offer, error) {
	select {
	case <-time.After(s.Latency):
		return Offer{s.Name, s.Cents}, nil
	case <-ctx.Done():
		return Offer{}, ctx.Err()
	}
}

// Sequential is the naive version: total latency is the SUM of all calls.
func Sequential(ctx context.Context, ss []Supplier) []Offer {
	var out []Offer
	for _, s := range ss {
		if o, err := s.Quote(ctx); err == nil {
			out = append(out, o)
		}
	}
	return out
}

// Search fans out one goroutine per supplier and fans the answers back into
// one channel. Latency is about the SLOWEST call, capped by ctx's deadline;
// suppliers that miss it are reported, not waited for.
func Search(ctx context.Context, ss []Supplier) (offers []Offer, missed int) {
	// Buffered to len(ss): a sender can never block, so none can leak.
	results := make(chan Offer, len(ss))
	var wg sync.WaitGroup
	for _, s := range ss {
		wg.Go(func() {
			if o, err := s.Quote(ctx); err == nil {
				results <- o
			}
		})
	}
	go func() { wg.Wait(); close(results) }() // close once, after all senders
	for o := range results {
		offers = append(offers, o)
	}
	// Arrival order is random, so impose an order before returning.
	sort.Slice(offers, func(i, j int) bool { return offers[i].Cents < offers[j].Cents })
	return offers, len(ss) - len(offers)
}
