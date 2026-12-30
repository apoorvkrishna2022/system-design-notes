// Orchestrated saga: an e-commerce order spanning inventory, payment, shipping.
package main

import (
	"errors"
	"fmt"
)

// Shop holds the state of three "services", each with its own database.
type Shop struct {
	Reserved, Charged, Shipped map[string]bool
	NoCourier                  bool
}

func NewShop() *Shop {
	return &Shop{Reserved: map[string]bool{}, Charged: map[string]bool{}, Shipped: map[string]bool{}}
}

func (s *Shop) Steps(trace func(string)) []Step {
	set := func(m map[string]bool, v bool, msg string) func(string) error {
		return func(id string) error { m[id] = v; trace(msg + " " + id); return nil }
	}
	return []Step{
		{"reserve", set(s.Reserved, true, "reserve stock"), set(s.Reserved, false, "release stock")},
		{"charge", set(s.Charged, true, "charge card"), set(s.Charged, false, "refund card")},
		{"ship", func(id string) error {
			if s.NoCourier {
				return errors.New("no courier available")
			}
			return set(s.Shipped, true, "book courier")(id)
		}, set(s.Shipped, false, "cancel courier")},
	}
}

func main() {
	trace := func(m string) { fmt.Println("     ", m) }

	fmt.Println("WITHOUT a saga: run the steps and stop at the first error.")
	s := NewShop()
	s.NoCourier = true
	for _, st := range s.Steps(trace) {
		if err := st.Do("o1"); err != nil {
			fmt.Println("   failed:", err)
			break
		}
	}
	fmt.Printf("   left behind: reserved=%v charged=%v shipped=%v\n", s.Reserved["o1"], s.Charged["o1"], s.Shipped["o1"])

	fmt.Println("WITH a saga: compensations run in reverse.")
	s = NewShop()
	s.NoCourier = true
	o := &Orchestrator{Steps: s.Steps(trace), Log: NewMemLog()}
	fmt.Println("   result:", o.Run("o2"))
	fmt.Printf("   reserved=%v charged=%v\n", s.Reserved["o2"], s.Charged["o2"])

	fmt.Println("Orchestrator crashes after 2 steps, then a new one resumes from the log.")
	s = NewShop()
	log := NewMemLog()
	o = &Orchestrator{Steps: s.Steps(trace), Log: log, CrashAfter: 2}
	fmt.Println("   result:", o.Run("o3"))
	o = &Orchestrator{Steps: s.Steps(trace), Log: log}
	fmt.Println("   resume:", o.Run("o3"), "shipped:", s.Shipped["o3"])
}
