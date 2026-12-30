// Command timeout shows why every remote call needs a time limit.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// gateway stands in for a third-party card processor.
type gateway struct{ delay time.Duration }

func (g gateway) Charge(ctx context.Context, cents int) (string, error) {
	select {
	case <-time.After(g.delay):
		return fmt.Sprintf("charged %d", cents), nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	slow := gateway{delay: 500 * time.Millisecond} // a "hung" dependency
	charge := func(ctx context.Context) (string, error) { return slow.Charge(ctx, 999) }

	fmt.Println("== WITHOUT a timeout ==")
	start := time.Now()
	res, err := charge(context.Background())
	fmt.Printf("caller was stuck for %v, then got %q err=%v\n", time.Since(start).Round(10*time.Millisecond), res, err)

	fmt.Println("\n== WITH a 100ms timeout ==")
	start = time.Now()
	_, err = Call(context.Background(), 100*time.Millisecond, charge)
	fmt.Printf("caller freed after %v: %v\n", time.Since(start).Round(10*time.Millisecond), err)
	if errors.Is(err, ErrTimeout) {
		fmt.Println("a timed-out charge is NOT a failed charge: reconcile it, or retry with an idempotency key")
	}
}
