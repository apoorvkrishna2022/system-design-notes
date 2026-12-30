// Visitor: many operations over a cloud invoice with several line-item types.
package main

import "fmt"

// WITHOUT: each operation is a type switch. Support and Bundle were added
// later and this one was not updated; it compiles and quietly undercharges.
func naiveTotal(items []any) (cents int) {
	for _, it := range items {
		switch v := it.(type) {
		case Compute:
			cents += v.Hours * v.CentsHour
		case Storage:
			cents += v.GB * v.CentsGB
		}
	}
	return cents
}

func invoice() Bundle {
	return Bundle{"march", []LineItem{
		Compute{Hours: 100, CentsHour: 8},
		Bundle{"analytics", []LineItem{Storage{GB: 500, CentsGB: 2}, Compute{Hours: 10, CentsHour: 40}}},
		Support{FlatCents: 2900},
	}}
}

func main() {
	fmt.Println("== WITHOUT: type switch ==")
	var raw []any
	for _, i := range invoice().Items {
		raw = append(raw, i)
	}
	fmt.Println("total:", naiveTotal(raw), " <- bundle and support silently skipped")

	fmt.Println("\n== WITH: visitors ==")
	inv := invoice()
	p, total, tax := &Printer{}, &Total{}, &Tax{}
	for _, v := range []Visitor{p, total, tax} {
		inv.Accept(v)
	}
	fmt.Print(p.Out.String())
	fmt.Printf("total=%d tax=%d due=%d\n", total.Cents, tax.Cents, total.Cents+tax.Cents)
}
