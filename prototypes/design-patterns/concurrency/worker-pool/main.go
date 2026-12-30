// Command worker-pool: thumbnail generation for uploaded images.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// gauge tracks how many resizes run at once (each would hold a bitmap in RAM).
type gauge struct{ now, peak atomic.Int64 }

func (g *gauge) resize() {
	n := g.now.Add(1)
	for old := g.peak.Load(); n > old && !g.peak.CompareAndSwap(old, n); old = g.peak.Load() {
	}
	time.Sleep(5 * time.Millisecond) // simulated CPU work
	g.now.Add(-1)
}

func main() {
	const uploads = 500

	var bad gauge
	var wg sync.WaitGroup
	for range uploads {
		wg.Go(bad.resize)
	}
	wg.Wait()
	fmt.Printf("WITHOUT: goroutine per upload -> peak %d resizes at once (%d MB at 20 MB each)\n",
		bad.peak.Load(), bad.peak.Load()*20)

	var good gauge
	pool := NewPool(8, uploads)
	start := time.Now()
	for i := range uploads {
		_ = pool.Submit(func() error {
			if i == 42 {
				panic("corrupt JPEG")
			}
			good.resize()
			return nil
		})
	}
	errs := pool.Close()
	fmt.Printf("WITH:    pool of 8 workers    -> peak %d at once, %d jobs in %v, errors: %v\n",
		good.peak.Load(), uploads, time.Since(start).Round(time.Millisecond), errs)

	small := NewPool(1, 2)
	rejected := 0
	for range 10 {
		if small.Submit(func() error { time.Sleep(5 * time.Millisecond); return nil }) != nil {
			rejected++
		}
	}
	small.Close()
	fmt.Printf("Overload: queue of 2, 10 instant submits -> %d rejected (load shedding)\n", rejected)
}
