package main

import (
	"context"
	"strconv"
	"strings"
	"sync"
)

// Payment is one parsed row of a settlement file.
type Payment struct {
	ID       string
	Cents    int64
	Currency string
}

// Source emits lines. Every send also watches ctx so that a consumer that
// stops early does not leave this goroutine blocked forever (a leak).
func Source(ctx context.Context, wg *sync.WaitGroup, lines []string) <-chan string {
	out := make(chan string)
	wg.Go(func() {
		defer close(out) // the sender closes: it alone knows there is no more
		for _, l := range lines {
			select {
			case out <- l:
			case <-ctx.Done():
				return
			}
		}
	})
	return out
}

// Stage is the reusable middle of a pipeline: receive, transform, send.
// Returning ok=false drops the item.
func Stage[In, Out any](ctx context.Context, wg *sync.WaitGroup, in <-chan In, f func(In) (Out, bool)) <-chan Out {
	out := make(chan Out)
	wg.Go(func() {
		defer close(out)
		for v := range in {
			r, ok := f(v)
			if !ok {
				continue
			}
			select {
			case out <- r:
			case <-ctx.Done():
				return
			}
		}
	})
	return out
}

func parse(line string) (Payment, bool) {
	f := strings.Split(line, ",")
	if len(f) != 3 {
		return Payment{}, false
	}
	cents, err := strconv.ParseInt(f[1], 10, 64)
	return Payment{ID: f[0], Cents: cents, Currency: f[2]}, err == nil
}

func valid(p Payment) (Payment, bool) { return p, p.Cents > 0 }

// toUSD uses integer basis points: never use floats for money.
func toUSD(p Payment) (Payment, bool) {
	rate := map[string]int64{"USD": 10000, "EUR": 11000, "GBP": 12500}[p.Currency]
	return Payment{ID: p.ID, Cents: p.Cents * rate / 10000, Currency: "USD"}, rate != 0
}

// Settlement wires parse -> validate -> convert.
func Settlement(ctx context.Context, wg *sync.WaitGroup, lines []string) <-chan Payment {
	parsed := Stage(ctx, wg, Source(ctx, wg, lines), parse)
	return Stage(ctx, wg, Stage(ctx, wg, parsed, valid), toUSD)
}
