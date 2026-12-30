// Inbox (idempotent consumer): a payment provider redelivers webhooks.
package main

import "fmt"

func main() {
	m := Message{"evt_1", "asha", 500}

	r := NewWalletRepository()
	for range 3 {
		r.ApplyNaive(m)
	}
	fmt.Println("WITHOUT inbox, 3 deliveries of one +500 event: balance", r.Balance("asha"))

	r = NewWalletRepository()
	for i, crash := range []bool{true, false, false, false} {
		applied, err := r.ApplyOnce(m, crash)
		fmt.Printf("WITH inbox, delivery %d: applied=%v err=%v balance=%d\n", i+1, applied, err, r.Balance("asha"))
	}
}
