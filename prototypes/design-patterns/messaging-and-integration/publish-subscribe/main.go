// Publish/subscribe: an online shop announces "order.placed".
package main

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

const emailDelay = 20 * time.Millisecond

var errAnalyticsDown = errors.New("analytics service is down")

// checkoutDirect is the pain: checkout knows and waits for every consumer.
func checkoutDirect() error {
	time.Sleep(emailDelay)       // send email
	time.Sleep(time.Millisecond) // reserve stock
	// Recording analytics fails, and takes the whole order down with it.
	return fmt.Errorf("checkout failed: %w", errAnalyticsDown)
}

func main() {
	fmt.Println("WITHOUT pub/sub: checkout calls each service itself")
	start := time.Now()
	err := checkoutDirect()
	fmt.Printf("  order took %v, result: %v\n\n", time.Since(start).Round(time.Millisecond), err)

	fmt.Println("WITH pub/sub: checkout publishes one event and returns")
	b := NewBroker()
	var emails, stock, analytics atomic.Int64
	b.Subscribe("order.placed", "email", 100, func(Event) { time.Sleep(emailDelay); emails.Add(1) })
	b.Subscribe("order.placed", "inventory", 100, func(Event) { stock.Add(1) })
	slow := b.Subscribe("order.placed", "analytics", 2, func(Event) { time.Sleep(50 * time.Millisecond); analytics.Add(1) })

	start = time.Now()
	for i := 1; i <= 10; i++ {
		b.Publish(Event{Topic: "order.placed", OrderID: fmt.Sprintf("ord-%d", i)})
	}
	fmt.Printf("  10 orders published in %v\n", time.Since(start).Round(time.Millisecond))

	var fraud atomic.Int64
	b.Subscribe("order.placed", "fraud-check (added later)", 10, func(Event) { fraud.Add(1) })
	b.Publish(Event{Topic: "order.placed", OrderID: "ord-11"})
	b.Close()

	fmt.Printf("  email=%d inventory=%d analytics=%d (dropped %d: its mailbox holds only 2)\n",
		emails.Load(), stock.Load(), analytics.Load(), slow.Dropped())
	fmt.Printf("  fraud-check=%d: no publisher change needed, but no history either\n", fraud.Load())
}
