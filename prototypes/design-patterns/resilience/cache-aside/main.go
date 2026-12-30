// Command cache-aside serves a product catalogue.
package main

import (
	"fmt"
	"time"
)

func newShop() *Products {
	return &Products{db: &DB{rows: map[string]string{"p1": "$10"}}, cache: NewCache(100, time.Minute)}
}

// race: a slow reader reads the old price, an update completes, and only then
// does the reader fill the cache.
func race(p *Products) {
	p.db.OnRead = func() {
		p.db.OnRead = nil
		p.Update("p1", "$20")
	}
	p.Get("p1")
}

func main() {
	p := newShop()
	fmt.Println("== WITHOUT a cache ==")
	for range 1000 {
		p.db.Read("p1")
	}
	fmt.Println("  1000 page views -> database reads:", p.db.Reads)

	fmt.Println("\n== WITH cache-aside ==")
	p = newShop()
	for range 1000 {
		p.Get("p1")
	}
	fmt.Println("  1000 page views -> database reads:", p.db.Reads)

	p.db.Write("p1", "$15")
	fmt.Println("  database written directly, cache not told: shows", p.Get("p1"), "(stale)")
	p.Update("p1", "$15")
	fmt.Println("  Update() invalidates: shows", p.Get("p1"))

	fmt.Println("\n== the race invalidation does not solve ==")
	p = newShop()
	race(p)
	fmt.Println("  database: $20, cache:", p.Get("p1"), "(stale until the TTL expires)")
	fmt.Println("  mitigations: short TTL, versioned writes, or a fill lease")
}
