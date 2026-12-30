// Transactional outbox: an order must never be saved without its event.
package main

import "fmt"

func main() {
	db, b := NewMemDB(), &Broker{Down: true}
	fmt.Println("WITHOUT outbox (dual write), broker is down:")
	fmt.Println("   error:", PlaceOrderDualWrite(db, b, "o1"))
	fmt.Printf("   order saved=%v, events delivered=%v  <- lost\n", db.Orders["o1"].ID != "", b.Delivered)

	fmt.Println("WITH outbox:")
	db = NewMemDB()
	fmt.Println("   place order while broker down, error:", PlaceOrder(db, "o2"))
	fmt.Println("   relay:", Relay(db, b, false), "| pending:", len(db.Unsent()))
	b.Down = false
	fmt.Println("   broker back; relay:", Relay(db, b, true))
	fmt.Println("   restart relay:", Relay(db, b, false), "| pending:", len(db.Unsent()))
	fmt.Println("   delivered:", b.Delivered, " <- duplicate; consumers must dedupe (see ../inbox)")
}
