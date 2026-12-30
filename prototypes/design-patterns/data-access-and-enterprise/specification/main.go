// Demo of the Specification pattern on payment fraud screening.
package main

import "fmt"

var payments = []Payment{
	{"p1", 90_000, "IN", 400, false},
	{"p2", 90_000, "IN", 400, true},
	{"p3", 100, "XX", 2, false},
	{"p4", 100, "XX", 90, false},
}

func ids(ps []Payment) (out []string) {
	for _, p := range ps {
		out = append(out, p.ID)
	}
	return out
}

func main() {
	fmt.Println("WITHOUT: the rule is written twice and one copy gets edited")
	inMemory := func(p Payment) bool { return !p.Verified && p.Cents > 50_000 }
	query := "SELECT * FROM payments WHERE cents > 100000 AND NOT verified" // stale threshold
	fmt.Printf("  checkout flags p1: %v; nightly report runs: %s\n", inMemory(payments[0]), query)

	fmt.Println("WITH: one composed specification, used two ways")
	rule := NeedsReview()
	fmt.Println("  in memory:", ids(Select(payments, rule)))
	where, args := rule.SQL()
	fmt.Println("  SQL WHERE:", where)
	fmt.Println("  args:     ", args)
	fmt.Println("  reused:    big but verified:", ids(Select(payments, And(AmountOver(50_000), Verified()))))
}
