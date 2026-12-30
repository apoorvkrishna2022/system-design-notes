// Priority queue: a notification sender that can send one message per tick.
package main

import "fmt"

// Priority levels: a smaller number is more urgent.
const (
	OTP       = 0 // login codes
	Receipt   = 1
	Marketing = 2
)

type Notification struct {
	Name     string
	Priority int
	Enqueued int // tick
	seq      int // arrival number, keeps equal keys FIFO (a heap is not stable)
}

// Policy turns a notification into its sort key.
type Policy func(Notification) int

func FIFO(Notification) int     { return 0 }
func Strict(n Notification) int { return n.Priority }

// Aging lets a message overtake newer urgent ones after waiting long enough:
// each priority level is worth a head start of `step` ticks. The key never
// changes after insertion, so the heap needs no re-sorting.
func Aging(step int) Policy {
	return func(n Notification) int { return n.Enqueued + n.Priority*step }
}

type Stats struct {
	OTPAvg      float64 // mean wait of sent login codes, in ticks
	PromoWorst  int     // longest promo wait, including promos still queued at the end
	PromoUnsent int
}

// simulate queues a marketing blast, then an OTP every tick.
func simulate(p Policy, ticks int) (st Stats) {
	otpTotal, otpSent := 0, 0
	h := NewHeap(func(a, b Notification) bool {
		if ka, kb := p(a), p(b); ka != kb {
			return ka < kb
		}
		return a.seq < b.seq
	})
	seq := 0
	push := func(name string, prio, tick int) {
		seq++
		h.Push(Notification{name, prio, tick, seq})
	}
	for range 20 {
		push("promo", Marketing, 0)
	}
	for t := range ticks {
		push("otp", OTP, t)
		n, _ := h.Pop() // send capacity: one per tick
		wait := t - n.Enqueued
		if n.Priority == OTP {
			otpTotal += wait
			otpSent++
		} else {
			st.PromoWorst = max(st.PromoWorst, wait)
		}
	}
	for {
		n, ok := h.Pop()
		if !ok {
			break
		}
		if n.Priority == Marketing {
			st.PromoUnsent++
			// Count its wait too, or total starvation would read as "0".
			st.PromoWorst = max(st.PromoWorst, ticks-n.Enqueued)
		}
	}
	if otpSent > 0 {
		st.OTPAvg = float64(otpTotal) / float64(otpSent)
	}
	return st
}

func main() {
	fmt.Println("20 promos are queued, then a login code arrives every tick; 1 send per tick")
	for _, c := range []struct {
		name string
		p    Policy
	}{
		{"WITHOUT priority (FIFO)", FIFO},
		{"WITH strict priority", Strict},
		{"WITH aging, step 10", Aging(10)},
		{"WITH aging, step 30", Aging(30)},
	} {
		s := simulate(c.p, 100)
		fmt.Printf("  %-25s avg OTP wait=%4.1f  worst promo wait=%2d  promos never sent=%2d\n",
			c.name, s.OTPAvg, s.PromoWorst, s.PromoUnsent)
	}
	fmt.Println("Aging is a dial: a bigger step favours OTPs and makes promos wait longer.")
}
