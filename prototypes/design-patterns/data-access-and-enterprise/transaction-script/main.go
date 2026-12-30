// Demo comparing Transaction Script with Domain Model on account debits.
package main

import "fmt"

func main() {
	fmt.Println("Transaction Script: fine for one use case")
	db := map[string]*Row{"ada": {Cents: 1000, Overdraft: 500}}
	fmt.Println("  withdraw 1200:", withdrawScript(db, "ada", 1200), "balance:", db["ada"].Cents)
	fmt.Println("...the second script forgets the overdraft limit")
	fmt.Println("  fee 900:", chargeFeeScript(db, "ada", 900), "balance:", db["ada"].Cents, "(limit was -500)")

	fmt.Println("Domain Model: the invariant lives in one place")
	a := NewAccount(1000, 500)
	fmt.Println("  withdraw 1200:", a.Withdraw(1200), "balance:", a.Balance())
	fmt.Println("  fee 900:", a.ChargeFee(900), "balance:", a.Balance())
	a.Freeze()
	fmt.Println("  frozen withdraw:", a.Withdraw(1), "| frozen fee:", a.ChargeFee(100), "balance:", a.Balance())
}
