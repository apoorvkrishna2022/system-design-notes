// Command write-behind counts video views.
package main

import (
	"errors"
	"fmt"
)

type db struct {
	views  map[string]int
	writes int
	down   bool
}

func (d *db) save(deltas map[string]int) error {
	if d.down {
		return errors.New("database unavailable")
	}
	for k, n := range deltas {
		d.views[k] += n
		d.writes++
	}
	return nil
}

func view(c *Counter, n int) {
	for i := range n {
		c.Incr(fmt.Sprintf("video-%d", i%3))
	}
}

func main() {
	fmt.Println("== WITHOUT write-behind: one database write per view ==")
	d := &db{views: map[string]int{}}
	for range 3000 {
		_ = d.save(map[string]int{"video-0": 1})
	}
	fmt.Println("  3000 views -> row writes:", d.writes)

	fmt.Println("\n== WITH write-behind ==")
	d = &db{views: map[string]int{}}
	c := NewCounter(d.save)
	view(c, 3000)
	_ = c.Flush()
	fmt.Printf("  3000 views -> row writes: %d, stored %v\n", d.writes, d.views)

	d.down = true
	view(c, 300)
	fmt.Println("  flush while database down:", c.Flush())
	d.down = false
	_ = c.Flush()
	fmt.Println("  after recovery:", d.views)

	view(c, 300)
	c = NewCounter(d.save) // process crashes before flushing: memory is gone
	_ = c.Flush()
	fmt.Println("\n== the price: crash before flush ==")
	fmt.Println("  300 acknowledged views lost, database still:", d.views)
}
