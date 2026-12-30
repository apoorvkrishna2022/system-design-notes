// Strangler fig: move a monolith's invoice endpoint to a new service gradually.
package main

import "fmt"

// Invoice total for user id, in paise. Legacy truncates GST to whole rupees.
func legacyInvoice(id int, _ string) string { return fmt.Sprintf("total=%d", id*118/100*100) }

// buggyInvoice keeps the paise: a behaviour change shadow traffic should catch.
func buggyInvoice(id int, _ string) string { return fmt.Sprintf("total=%d", id*118) }

// fixedInvoice is the new service after the rounding difference was fixed.
var fixedInvoice Handler = legacyInvoice

func countModern(n *int, h Handler) Handler {
	return func(id int, p string) string { *n++; return h(id, p) }
}

func main() {
	fmt.Println("WITHOUT: rewrite everything, switch on one weekend, hope.")
	fmt.Println("WITH a strangler facade:")
	f := NewFacade()
	served := 0
	f.Set("/invoice", Route{Legacy: legacyInvoice, Modern: countModern(&served, buggyInvoice), Shadow: true})
	for id := range 200 {
		f.Handle(id, "/invoice")
	}
	fmt.Printf("   shadow run: %d mismatches, users unaffected, e.g. %s\n", len(f.Mismatches), f.Mismatches[0])

	for _, pct := range []int{5, 50, 100} {
		served = 0
		f.Set("/invoice", Route{Legacy: legacyInvoice, Modern: countModern(&served, fixedInvoice), Percent: pct})
		for id := range 200 {
			f.Handle(id, "/invoice")
		}
		fmt.Printf("   canary %3d%%: new system served %d/200\n", pct, served)
	}
	f.Set("/invoice", Route{Legacy: legacyInvoice, Percent: 0})
	fmt.Println("   rollback is one table change:", f.Handle(7, "/invoice"))
}
