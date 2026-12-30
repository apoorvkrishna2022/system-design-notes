// Command graceful-shutdown deploys a new version while emails are being sent.
// A real program starts the drain from signal.NotifyContext on SIGTERM.
package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

func load(s *Server, sent, lost *atomic.Int64) {
	for i := range 20 {
		d := time.Duration(10+i*5) * time.Millisecond
		_ = s.Submit(func(ctx context.Context) {
			select {
			case <-time.After(d):
				sent.Add(1)
			case <-ctx.Done():
				lost.Add(1)
			}
		})
	}
	time.Sleep(20 * time.Millisecond)
}

func main() {
	var sent, lost atomic.Int64
	fmt.Println("== WITHOUT graceful shutdown: kill during a deploy ==")
	s := NewServer()
	load(s, &sent, &lost)
	s.Kill()
	fmt.Printf("  sent=%d lost=%d\n", sent.Load(), lost.Load())

	for _, grace := range []time.Duration{time.Second, 30 * time.Millisecond} {
		sent.Store(0)
		lost.Store(0)
		fmt.Printf("\n== WITH graceful shutdown, grace period %v ==\n", grace)
		s = NewServer()
		load(s, &sent, &lost)
		ctx, cancel := context.WithTimeout(context.Background(), grace)
		errc := make(chan error)
		go func() { errc <- s.Shutdown(ctx) }()
		for s.Ready() {
			time.Sleep(time.Millisecond)
		}
		fmt.Println("  new job while draining:", s.Submit(func(context.Context) {}))
		err := <-errc
		cancel()
		fmt.Printf("  sent=%d lost=%d err=%v\n", sent.Load(), lost.Load(), err)
	}
}
