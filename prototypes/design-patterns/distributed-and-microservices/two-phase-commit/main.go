// Two-phase commit: move money between accounts in two different databases.
package main

import "fmt"

func main() {
	a, b := &Bank{Balance: 100}, &Bank{Balance: 100}
	show := func(label string) {
		fmt.Printf("   %-34s A=%d B=%d total=%d\n", label, a.Balance, b.Balance, a.Balance+b.Balance)
	}

	fmt.Println("WITHOUT 2PC: two independent commits, crash in between.")
	a.Balance -= 30
	show("debit committed, credit never ran:")
	a.Balance += 30

	fmt.Println("WITH 2PC:")
	c := NewCoordinator()
	fmt.Println("   t1:", c.Run("t1", NoCrash, Change{a, -30}, Change{b, 30}))
	show("after t1:")
	fmt.Println("   t2:", c.Run("t2", NoCrash, Change{b, 30}, Change{a, -500}))
	show("after t2 (aborted):")

	fmt.Println("The cost: coordinator dies after everyone voted yes.")
	fmt.Println("   t3:", c.Run("t3", AfterPrepare, Change{a, -10}, Change{b, 10}))
	fmt.Println("   A in doubt:", a.InDoubt(), "| t4:", c.Run("t4", NoCrash, Change{a, -1}, Change{b, 1}))
	c.Recover()
	show("recovered, no decision -> abort:")
	fmt.Println("   t5:", c.Run("t5", AfterDecision, Change{a, -10}, Change{b, 10}))
	c.Recover()
	show("recovered, decision logged -> commit:")
}
