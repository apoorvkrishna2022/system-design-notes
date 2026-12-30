// Command actor-model: each bank account is an actor.
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// WITHOUT: shared balance, check and debit are separate steps.
	var mu sync.Mutex
	shared, paid := int64(100), 0
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			mu.Lock()
			enough := shared >= 100
			mu.Unlock()
			time.Sleep(time.Millisecond) // fraud check between check and act
			if enough {
				mu.Lock()
				shared -= 100
				paid++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Printf("WITHOUT: $1.00 balance, 10 withdrawals of $1.00 -> %d succeeded, balance %d cents\n", paid, shared)

	acct := SpawnAccount()
	acct.Deposit(100)
	ok := 0
	for range 10 {
		wg.Go(func() {
			if _, err := acct.Withdraw(100); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	b, _ := acct.Balance()
	fmt.Printf("WITH:    actor, same requests                 -> %d succeeded, balance %d cents\n", ok, b)

	acct.Deposit(500)
	_, err := acct.ask(crash, 0)
	b, _ = acct.Balance()
	fmt.Printf("Supervision: %v; restarted, balance recovered = %d cents\n", err, b)
	acct.Stop()
	_, err = acct.Balance()
	fmt.Println("After stop:", err, "| restarts:", acct.restarts)
}
