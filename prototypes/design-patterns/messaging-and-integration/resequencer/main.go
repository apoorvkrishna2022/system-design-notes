// Resequencer: account events arrive out of order from parallel consumers.
package main

import (
	"fmt"
	"strings"
)

type bank struct {
	balance  map[string]int
	rejected []string
}

func (b *bank) apply(e Event) {
	_, open := b.balance[e.Account]
	switch {
	case e.Kind == "open":
		b.balance[e.Account] = 0
	case !open:
		b.rejected = append(b.rejected, fmt.Sprintf("%s#%d %s: no such account", e.Account, e.Seq, e.Kind))
	case e.Kind == "withdraw" && b.balance[e.Account] < e.Cents:
		b.rejected = append(b.rejected, fmt.Sprintf("%s#%d withdraw: insufficient funds", e.Account, e.Seq))
	case e.Kind == "withdraw":
		b.balance[e.Account] -= e.Cents
	default:
		b.balance[e.Account] += e.Cents
	}
}

var arrivals = []Event{
	{"ann", 3, "withdraw", 70},
	{"bob", 1, "open", 0},
	{"ann", 1, "open", 0},
	{"bob", 2, "deposit", 40},
	{"ann", 2, "deposit", 100},
}

func report(b *bank) {
	fmt.Printf("  balances %v\n  rejected: [%s]\n", b.balance, strings.Join(b.rejected, "; "))
}

func main() {
	fmt.Println("WITHOUT: apply in arrival order")
	b := &bank{balance: map[string]int{}}
	for _, e := range arrivals {
		b.apply(e)
	}
	report(b)

	fmt.Println("\nWITH a resequencer")
	b = &bank{balance: map[string]int{}}
	r := New(3)
	for _, e := range arrivals {
		out := r.Push(e)
		var names []string
		for _, o := range out {
			names = append(names, fmt.Sprintf("%s#%d", o.Account, o.Seq))
			b.apply(o)
		}
		fmt.Printf("  got %s#%d, released %v\n", e.Account, e.Seq, names)
	}
	report(b)

	fmt.Println("\nA lost event (bob#3) must not block bob forever (buffer limit 3)")
	for seq := 4; seq <= 7; seq++ {
		out := r.Push(Event{"bob", seq, "deposit", 1})
		fmt.Printf("  got bob#%d, released %d\n", seq, len(out))
		for _, o := range out {
			b.apply(o)
		}
	}
	fmt.Printf("  gaps reported for %v, bob=%d\n", r.Gaps, b.balance["bob"])
}
