// State: the lifecycle of a card payment.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// WITHOUT: booleans. 2^3 combinations, most of them meaningless, and every
// method must remember every flag.
type naivePayment struct {
	captured, canceled, refunded bool
	moved                        int
}

func (p *naivePayment) capture() {
	if !p.captured { // forgot: canceled
		p.captured = true
		p.moved += 100
	}
}
func (p *naivePayment) refund() {
	if !p.refunded { // forgot: captured
		p.refunded = true
		p.moved -= 100
	}
}

func main() {
	fmt.Println("== WITHOUT: flags ==")
	a := &naivePayment{canceled: true}
	a.capture()
	fmt.Printf("captured a canceled payment: moved=%d\n", a.moved)
	b := &naivePayment{}
	b.refund()
	fmt.Printf("refunded money never taken:  moved=%d\n", b.moved)

	fmt.Println("\n== WITH: states ==")
	p := NewPayment(100)
	for _, step := range []struct {
		op string
		f  func() error
	}{
		{"refund", p.Refund}, {"capture", p.Capture}, {"confirm", p.Confirm},
		{"capture", p.Capture}, {"cancel", p.Cancel}, {"refund", p.Refund}, {"refund", p.Refund},
	} {
		err := step.f()
		st, moved := p.Status()
		fmt.Printf("%-8s -> %-10s moved=%-3d err=%v\n", step.op, st, moved, err)
	}

	fmt.Println("\n== 50 concurrent capture requests (client retries) ==")
	p = NewPayment(100)
	if err := p.Confirm(); err != nil {
		panic(err)
	}
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if p.Capture() == nil {
				ok.Add(1)
			}
		})
	}
	wg.Wait()
	_, moved := p.Status()
	fmt.Printf("succeeded=%d moved=%d\n", ok.Load(), moved)
}
