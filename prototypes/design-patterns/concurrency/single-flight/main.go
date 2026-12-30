// Command single-flight: a hot product page whose cache entry just expired.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type db struct{ queries atomic.Int64 }

func (d *db) product(id string) (string, error) {
	d.queries.Add(1)
	time.Sleep(20 * time.Millisecond)
	return "product " + id, nil
}

func stampede(n int, get func()) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range n {
		wg.Go(func() { <-start; get() })
	}
	close(start)
	wg.Wait()
}

func main() {
	var bad, good db
	stampede(500, func() { bad.product("42") })
	fmt.Printf("WITHOUT: 500 requests miss the cache together -> %d database queries\n", bad.queries.Load())

	var g Group[string]
	var shared atomic.Int64
	stampede(500, func() {
		_, s, _ := g.Do("42", func() (string, error) { return good.product("42") })
		if s {
			shared.Add(1)
		}
	})
	fmt.Printf("WITH:    single-flight                        -> %d query, %d callers shared it\n", good.queries.Load(), shared.Load())

	g.Do("42", func() (string, error) { return good.product("42") })
	fmt.Println("Next request afterwards queries again (no caching): total", good.queries.Load())
}
