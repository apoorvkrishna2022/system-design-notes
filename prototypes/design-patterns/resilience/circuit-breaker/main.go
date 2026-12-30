// Command circuit-breaker protects checkout from a failing fraud-scoring service.
package main

import (
	"errors"
	"fmt"
	"time"
)

type fraudService struct {
	down  bool
	calls int
}

// Score takes 20ms to fail when down: a stand-in for waiting on a timeout.
func (f *fraudService) Score() error {
	f.calls++
	if f.down {
		time.Sleep(20 * time.Millisecond)
		return errors.New("fraud service timed out")
	}
	return nil
}

func run(n int, call func() error) (failed, fastFailed int, took time.Duration) {
	start := time.Now()
	for range n {
		if err := call(); errors.Is(err, ErrOpen) {
			fastFailed++
		} else if err != nil {
			failed++
		}
	}
	return failed, fastFailed, time.Since(start).Round(time.Millisecond)
}

func main() {
	svc := &fraudService{down: true}
	fmt.Println("== WITHOUT a breaker: every request waits for the dead service ==")
	f, _, took := run(30, svc.Score)
	fmt.Printf("  30 requests: %d slow failures, %d calls sent, %v\n", f, svc.calls, took)

	fmt.Println("\n== WITH a breaker (trip at 5 failures in 10) ==")
	svc.calls = 0
	b := New(10, 5, 2, 100*time.Millisecond)
	call := func() error { return b.Do(svc.Score) }
	f, fast, took := run(30, call)
	fmt.Printf("  30 requests: %d slow failures, %d fast rejections, %d calls sent, %v, state=%v\n", f, fast, svc.calls, took, b.State())

	fmt.Println("\n== cool-down passes, service still down: one probe, open again ==")
	time.Sleep(120 * time.Millisecond)
	svc.calls = 0
	run(10, call)
	fmt.Printf("  calls sent=%d state=%v\n", svc.calls, b.State())

	fmt.Println("\n== service recovers: probes succeed, circuit closes ==")
	svc.down, svc.calls = false, 0
	time.Sleep(120 * time.Millisecond)
	for i := range 3 {
		err := call()
		fmt.Printf("  request %d: err=%v state=%v\n", i+1, err, b.State())
	}
}
