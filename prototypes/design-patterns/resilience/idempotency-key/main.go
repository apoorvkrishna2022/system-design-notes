// Command idempotency-key shows a payment retried after its response is lost.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type bank struct {
	mu      sync.Mutex
	balance int
	charges int
}

func (b *bank) charge(cents int) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.balance -= cents
	b.charges++
	return fmt.Sprintf("receipt-%d", b.charges), nil
}

var errNetwork = errors.New("connection reset before the response arrived")

// send delivers a request but loses the first response on the way back.
func send(server func() (string, error)) (string, error) {
	if _, err := server(); err != nil {
		return "", err
	}
	return "", errNetwork // the server DID the work
}

func main() {
	fmt.Println("== WITHOUT idempotency key: client retries a lost response ==")
	b := &bank{balance: 10000}
	pay := func() (string, error) { return b.charge(2500) }
	_, err := send(pay)
	fmt.Println("  attempt 1:", err)
	res, _ := pay()
	fmt.Printf("  attempt 2: %s. charges=%d balance=%d  <- charged twice\n", res, b.charges, b.balance)

	fmt.Println("\n== WITH idempotency key ==")
	b = &bank{balance: 10000}
	s := NewStore(24 * time.Hour)
	handle := func(key, payload string) (string, bool, error) {
		return s.Do(key, payload, func() (string, error) { return b.charge(2500) })
	}
	_, err = send(func() (string, error) { r, _, e := handle("order-42", "amount=2500"); return r, e })
	fmt.Println("  attempt 1:", err)
	res, replayed, _ := handle("order-42", "amount=2500")
	fmt.Printf("  attempt 2: %s replayed=%v. charges=%d balance=%d\n", res, replayed, b.charges, b.balance)
	_, _, err = handle("order-42", "amount=9999")
	fmt.Println("  same key, other amount:", err)

	fmt.Println("\n== 50 concurrent duplicates ==")
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _, _ = handle("order-43", "amount=2500") }()
	}
	wg.Wait()
	fmt.Printf("  total charges=%d (one for order-42, one for order-43)\n", b.charges)
}
