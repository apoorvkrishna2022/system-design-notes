// Command refresh-ahead serves an exchange rate that is slow to fetch.
package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

var version atomic.Int64

func slowRate(string) (string, error) {
	time.Sleep(100 * time.Millisecond)
	return fmt.Sprintf("rate-v%d", version.Add(1)), nil
}

func get(c *Cache, label string) {
	start := time.Now()
	v, _ := c.Get("EURUSD")
	fmt.Printf("  %-28s %s in %v\n", label, v, time.Since(start).Round(10*time.Millisecond))
}

func main() {
	fmt.Println("== WITHOUT: plain TTL, the unlucky caller after expiry waits ==")
	c := New(slowRate, 200*time.Millisecond, 0)
	get(c, "cold")
	time.Sleep(250 * time.Millisecond)
	get(c, "just expired")

	fmt.Println("\n== WITH stale-while-revalidate ==")
	c = New(slowRate, 200*time.Millisecond, time.Minute)
	get(c, "cold")
	time.Sleep(250 * time.Millisecond)
	get(c, "just expired: stale, now")
	time.Sleep(150 * time.Millisecond)
	get(c, "after background refresh")
}
