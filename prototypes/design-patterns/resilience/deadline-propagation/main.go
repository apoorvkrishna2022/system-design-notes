// Command deadline-propagation shows a caller's time budget following a request
// across services: gateway -> orders -> database.
package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

var dbWork atomic.Int64 // milliseconds the database spent working

// database does its work in 10ms steps and stops if ctx is cancelled.
func database(ctx context.Context, cost time.Duration) error {
	for spent := time.Duration(0); spent < cost; spent += 10 * time.Millisecond {
		if err := ctx.Err(); err != nil {
			return err
		}
		time.Sleep(10 * time.Millisecond)
		dbWork.Add(10)
	}
	return nil
}

// orders is a downstream service. "header" is what arrived over the network.
func orders(header string, propagate bool) error {
	const dbCost = 200 * time.Millisecond
	ctx := context.Background() // the mistake: the caller's budget is dropped
	if propagate {
		var cancel context.CancelFunc
		ctx, cancel = Decode(ctx, header)
		defer cancel()
		time.Sleep(20 * time.Millisecond) // validation, auth...
		if err := Admit(ctx, dbCost); err != nil {
			return err
		}
	} else {
		time.Sleep(20 * time.Millisecond)
	}
	return database(ctx, dbCost)
}

func gateway(budget time.Duration, propagate bool) {
	dbWork.Store(0)
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- orders(Encode(ctx), propagate) }()

	select {
	case err := <-done:
		fmt.Printf("  budget %v: downstream answered: %v\n", budget, err)
	case <-ctx.Done():
		fmt.Printf("  budget %v: gateway gave up (%v)\n", budget, ctx.Err())
		<-done // wait only so we can measure the wasted work
	}
	fmt.Printf("  database work performed: %dms\n", dbWork.Load())
}

func main() {
	fmt.Println("== WITHOUT propagation: downstream does not know the caller left ==")
	gateway(100*time.Millisecond, false)
	fmt.Println("\n== WITH propagation: 100ms budget cannot fit a 200ms query ==")
	gateway(100*time.Millisecond, true)
	fmt.Println("\n== WITH propagation and a generous budget ==")
	gateway(time.Second, true)
}
