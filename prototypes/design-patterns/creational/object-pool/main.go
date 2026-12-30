// Command object-pool is a small database connection pool.
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// burst runs n concurrent requests and returns how many failed.
func burst(n int, request func() error) (failed int, took time.Duration) {
	start := time.Now()
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			if request() != nil {
				mu.Lock()
				failed++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return failed, time.Since(start).Round(time.Millisecond)
}

func main() {
	fmt.Println("WITHOUT a pool (dial per request, server limit 10):")
	s := &Server{MaxConns: 10, Handshake: 20 * time.Millisecond}
	failed, took := burst(100, func() error {
		c, err := s.Dial()
		if err != nil {
			return err
		}
		defer c.Close()
		c.Query()
		return nil
	})
	_, dials := s.Stats()
	fmt.Printf("  100 requests: %d failed, %d handshakes, %v\n", failed, dials, took)

	fmt.Println("WITH a pool of 10:")
	s = &Server{MaxConns: 10, Handshake: 20 * time.Millisecond}
	p := NewPool(10, s.Dial)
	failed, took = burst(100, func() error {
		c, err := p.Acquire(context.Background())
		if err != nil {
			return err
		}
		defer p.Release(c)
		c.Query()
		return nil
	})
	_, dials = s.Stats()
	fmt.Printf("  100 requests: %d failed, %d handshakes, %v\n", failed, dials, took)

	fmt.Println("Failure cases:")
	small := NewPool(1, s.Dial)
	p.Close()
	a, _ := small.Acquire(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := small.Acquire(ctx)
	fmt.Println("  pool exhausted by a leak  ->", err)
	a.InTx = true
	small.Release(a)
	b, _ := small.Acquire(context.Background())
	fmt.Printf("  dirty conn handed back    -> reused=%t inTx=%t\n", a == b, b.InTx)
	b.Broken = true
	small.Release(b)
	c, _ := small.Acquire(context.Background())
	fmt.Printf("  broken conn handed back   -> reused=%t\n", b == c)
	small.Release(c)
	fmt.Println("  double release            ->", small.Release(c))
	small.Close()
	open, _ := s.Stats()
	fmt.Println("  open connections after Close:", open)
}
