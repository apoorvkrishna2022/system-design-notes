// Content-based router: send each payment to the right processor.
package main

import (
	"encoding/json"
	"fmt"
)

const config = `[
 {"name":"large-card-review", "method":"card", "min_amount":1000000, "to":"manual-review"},
 {"name":"india-upi",         "method":"upi",  "currency":"INR",     "to":"upi-switch"},
 {"name":"eur-bank",          "method":"bank", "currency":"EUR",     "to":"sepa-gateway"},
 {"name":"cards",             "method":"card",                       "to":"card-acquirer"}
]`

var payments = []Payment{
	{"p1", "card", "USD", 4_200},
	{"p2", "upi", "INR", 19_900},
	{"p3", "card", "USD", 2_500_000},
	{"p4", "bank", "EUR", 80_000},
	{"p5", "crypto", "BTC", 1},
}

// broadcast is the pain: everyone receives everything and filters by itself.
// The filters were written separately, so they overlap and leave holes.
func broadcast(p Payment) (handlers []string) {
	if p.Method == "card" {
		handlers = append(handlers, "card-acquirer")
	}
	if p.Amount >= 1_000_000 {
		handlers = append(handlers, "manual-review")
	}
	if p.Method == "upi" {
		handlers = append(handlers, "upi-switch")
	}
	if p.Currency == "EUR" && p.Method == "card" {
		handlers = append(handlers, "sepa-gateway")
	}
	return handlers
}

func main() {
	fmt.Println("WITHOUT a router: broadcast, each service filters")
	for _, p := range payments {
		h := broadcast(p)
		note := ""
		if len(h) > 1 {
			note = "  <- charged twice or held AND charged"
		} else if len(h) == 0 {
			note = "  <- silently lost"
		}
		fmt.Printf("  %s handled by %v%s\n", p.ID, h, note)
	}

	var rules []Rule
	if err := json.Unmarshal([]byte(config), &rules); err != nil {
		panic(err)
	}
	r := NewRouter(rules)
	fmt.Println("\nWITH a content-based router: one ordered rule table")
	for _, p := range payments {
		to, rule := r.Route(p)
		fmt.Printf("  %s %-6s %-3s %8d -> %-14s %s\n", p.ID, p.Method, p.Currency, p.Amount, to, rule)
	}

	fmt.Println("\nRule order matters: put \"cards\" first")
	wrong := NewRouter(append([]Rule{rules[3]}, rules[:3]...))
	to, _ := wrong.Route(payments[2])
	fmt.Printf("  p3 (25,000.00 USD) -> %s, review skipped\n", to)
}
