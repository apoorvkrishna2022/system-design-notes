// Command future-promise: rendering a product page from three backends.
package main

import (
	"context"
	"fmt"
	"time"
)

func fetch(v string, d time.Duration) func() (string, error) {
	return func() (string, error) { time.Sleep(d); return v, nil }
}

func main() {
	ms := time.Millisecond
	calls := []func() (string, error){fetch("Desk lamp", 80*ms), fetch("$39", 100*ms), fetch("4.6 stars", 120*ms)}

	start := time.Now()
	for _, c := range calls {
		_, _ = c()
	}
	fmt.Printf("WITHOUT: call, wait, call, wait -> %v\n", time.Since(start).Round(ms))

	ctx := context.Background()
	start = time.Now()
	name, price, rating := Async(calls[0]), Async(calls[1]), Async(calls[2])
	label := Then(price, func(p string) (string, error) { return "Price: " + p, nil })
	n, _ := name.Get(ctx)
	l, _ := label.Get(ctx)
	r, _ := rating.Get(ctx)
	fmt.Printf("WITH:    start all, then collect -> %v: %s | %s | %s\n", time.Since(start).Round(ms), n, l, r)

	short, cancel := context.WithTimeout(ctx, 20*ms)
	defer cancel()
	slow := Async(fetch("recommendations", 100*ms))
	_, err := slow.Get(short)
	fmt.Println("Caller timeout:", err)
	v, _ := slow.Get(ctx)
	fmt.Println("Same future later still yields:", v)

	// A promise can be completed by someone else, e.g. a payment webhook.
	p, paid := NewPromise[string]()
	go func() { time.Sleep(10 * ms); p.Resolve("captured", nil) }()
	status, _ := paid.Get(ctx)
	fmt.Println("Promise resolved by webhook:", status, "| second Resolve accepted:", p.Resolve("failed", nil))
}
