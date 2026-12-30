// Command structured-concurrency: placing an order needs stock, fraud and
// address checks; if one fails the others are pointless.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

var errFraud = errors.New("fraud check: card reported stolen")

var finished atomic.Int64 // checks that ran to completion

func check(ctx context.Context, d time.Duration, result error) error {
	select {
	case <-time.After(d):
		finished.Add(1)
		return result
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	ms := time.Millisecond
	// WITHOUT: fire and forget. The failure returns early; siblings keep going.
	errs := make(chan error, 3)
	bg := context.Background()
	start := time.Now()
	go func() { errs <- check(bg, 10*ms, errFraud) }()
	go func() { errs <- check(bg, 100*ms, nil) }()
	go func() { errs <- check(bg, 100*ms, nil) }()
	err := <-errs
	fmt.Printf("WITHOUT: returned after %v with %q; %d of 3 checks done, 2 still running unowned\n",
		time.Since(start).Round(ms), err, finished.Load())
	<-errs
	<-errs

	finished.Store(0)
	start = time.Now()
	g, ctx := WithContext(bg, 0)
	g.Go(func() error { return check(ctx, 10*ms, errFraud) })
	g.Go(func() error { return check(ctx, 100*ms, nil) })
	g.Go(func() error { return check(ctx, 100*ms, nil) })
	err = g.Wait()
	fmt.Printf("WITH:    returned after %v with %q; %d of 3 ran to the end, the rest were cancelled, none left\n",
		time.Since(start).Round(ms), err, finished.Load())

	start = time.Now()
	g, ctx = WithContext(bg, 2)
	for range 6 {
		g.Go(func() error { return check(ctx, 20*ms, nil) })
	}
	err = g.Wait()
	fmt.Printf("Limit 2: 6 tasks of 20ms took %v, err=%v\n", time.Since(start).Round(ms), err)
}
