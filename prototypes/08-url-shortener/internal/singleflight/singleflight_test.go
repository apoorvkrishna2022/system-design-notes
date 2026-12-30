package singleflight

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentCallersShareOneLoad(t *testing.T) {
	var g Group
	var loads atomic.Int32
	var wg sync.WaitGroup
	release := make(chan struct{})
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := g.Do("k", func() (string, error) {
				loads.Add(1)
				<-release
				return "v", nil
			})
			if v != "v" || err != nil {
				t.Error(v, err)
			}
		}()
	}
	time.Sleep(100 * time.Millisecond) // let every caller reach Do
	close(release)
	wg.Wait()
	if n := loads.Load(); n != 1 {
		t.Fatalf("%d loads, want 1", n)
	}
}
