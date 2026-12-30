// Observer: reacting to "order placed" without slowing down checkout.
package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

func slowEmail() { time.Sleep(50 * time.Millisecond) }

// WITHOUT: checkout knows every reaction and waits for each one.
func naiveCheckout(o OrderPlaced, stock, analytics *int) {
	*stock--
	slowEmail()
	*analytics += o.Cents
}

func main() {
	fmt.Println("== WITHOUT: direct calls ==")
	stock, revenue := 10, 0
	start := time.Now()
	for i := range 5 {
		naiveCheckout(OrderPlaced{fmt.Sprint(i), 100}, &stock, &revenue)
	}
	fmt.Printf("5 orders took %v; adding SMS means editing checkout\n", time.Since(start).Round(time.Millisecond))

	fmt.Println("\n== WITH: publish an event ==")
	bus := NewBus()
	var units, cents, mails atomic.Int64
	bus.Subscribe(16, func(OrderPlaced) { units.Add(1) })
	analytics := bus.Subscribe(16, func(o OrderPlaced) { cents.Add(int64(o.Cents)) })
	email := bus.Subscribe(2, func(OrderPlaced) { slowEmail(); mails.Add(1) })

	start = time.Now()
	for i := range 5 {
		bus.Publish(OrderPlaced{fmt.Sprint(i), 100})
	}
	fmt.Printf("5 publishes took %v\n", time.Since(start).Round(time.Millisecond))

	analytics.Cancel() // drains first, then stops
	bus.Publish(OrderPlaced{"after-cancel", 100})
	bus.Close()
	fmt.Printf("inventory=%d analytics_cents=%d (cancelled before order 6)\n", units.Load(), cents.Load())
	fmt.Printf("email sent=%d dropped=%d  <- slow observer overflowed its queue of 2\n", mails.Load(), email.Dropped())
}
