// Command monitor-object: a small database connection pool.
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	const queries = 40

	// WITHOUT: callers poll a shared counter, each managing the lock itself.
	var mu sync.Mutex
	free, polls := 3, 0
	var wg sync.WaitGroup
	for range queries {
		wg.Go(func() {
			for {
				mu.Lock()
				polls++
				if free > 0 {
					free--
					mu.Unlock()
					break
				}
				mu.Unlock()
				time.Sleep(100 * time.Microsecond)
			}
			time.Sleep(2 * time.Millisecond)
			mu.Lock()
			free++
			mu.Unlock()
		})
	}
	wg.Wait()
	fmt.Printf("WITHOUT: busy polling -> %d lock-and-check rounds for %d queries\n", polls, queries)

	pool := NewConnPool(3)
	used := map[int]int{}
	for range queries {
		wg.Go(func() {
			c, err := pool.Get()
			if err != nil {
				return
			}
			defer pool.Put(c)
			time.Sleep(2 * time.Millisecond)
			mu.Lock()
			used[c.ID]++
			mu.Unlock()
		})
	}
	wg.Wait()
	fmt.Printf("WITH:    monitor      -> sleepers are woken on Put; queries per connection: %v\n", used)

	c, _ := pool.Get()
	fmt.Println("Put once:", pool.Put(c), "| Put twice:", pool.Put(c))
	pool.Shutdown()
	_, err := pool.Get()
	fmt.Println("Get after shutdown:", err)
}
