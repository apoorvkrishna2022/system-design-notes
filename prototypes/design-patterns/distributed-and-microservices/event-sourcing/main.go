// Event sourcing: a wallet ledger.
package main

import (
	"fmt"
	"log"
	"sync"
)

func main() {
	fmt.Println("WITHOUT: `balance = 40` overwrites history. Why is it 40? Nobody knows.")
	s := NewEventStore()
	for i := range 1000 {
		if err := s.Append("w1", i, Event{Kind: Deposited, Paise: 100}); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println("WITH: 1000 deposits stored as facts.")
	a, n := Rehydrate(s, "w1", Account{})
	fmt.Printf("   balance %d after replaying %d events\n", a.Balance, n)

	snapshot := a
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Go(func() { results <- Withdraw(s, "w1", 80000) })
	}
	wg.Wait()
	fmt.Println("   two concurrent withdrawals of 80000:", <-results, "|", <-results)

	a, n = Rehydrate(s, "w1", snapshot)
	fmt.Printf("   balance %d from snapshot, replayed only %d event(s)\n", a.Balance, n)

	past := Account{}
	for _, e := range s.Load("w1", 0)[:250] {
		past = past.Apply(e)
	}
	fmt.Println("   time travel, balance at version 250:", past.Balance)
}
