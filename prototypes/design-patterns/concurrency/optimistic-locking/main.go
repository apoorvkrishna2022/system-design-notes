// Command optimistic-locking: concurrent withdrawals from one wallet.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func think() { time.Sleep(time.Millisecond) }

func main() {
	const n, amount = 20, 100
	bad := &AccountRepo{row: Account{Cents: n * amount}}
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			a := bad.Load()
			think()
			a.Cents -= amount
			bad.SaveBlind(a)
		})
	}
	wg.Wait()
	fmt.Printf("WITHOUT: %d withdrawals of $1 from $%d -> balance $%.2f, should be $0.00 (lost updates)\n",
		n, n, float64(bad.Load().Cents)/100)

	good := &AccountRepo{row: Account{Cents: n * amount}}
	var conflicts atomic.Int64
	for range n {
		wg.Go(func() {
			c, err := Withdraw(good, amount, n, think)
			conflicts.Add(int64(c))
			if err != nil {
				fmt.Println("error:", err)
			}
		})
	}
	wg.Wait()
	fmt.Printf("WITH:    version check + retry -> balance $%.2f, %d conflicts retried\n",
		float64(good.Load().Cents)/100, conflicts.Load())
	_, err := Withdraw(good, amount, 1, think)
	fmt.Println("Overdraft attempt:", err)
}
