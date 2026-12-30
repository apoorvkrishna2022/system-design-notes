// Command load-shedding overloads a server 3x, in virtual time so that the
// numbers are exactly repeatable.
package main

import "fmt"

type request struct {
	arrived int
	prio    Priority
	release func()
}

type report struct{ offered, good, wasted, shed [3]int }

const (
	perTick  = 10 // requests the server can finish per tick
	deadline = 5  // ticks after which the client has given up
	ticks    = 200
)

// simulate offers 30 requests per tick (2 critical, 14 normal, 14 background).
// A nil shedder means "accept everything".
func simulate(s *Shedder) (r report, maxQueue int) {
	var queue []request
	// After the last tick of traffic, keep going until the queue is drained.
	for now := 0; now < ticks || len(queue) > 0; now++ {
		offered := 30
		if now >= ticks {
			offered = 0
		}
		for i := range offered {
			p := Background
			if i%15 == 0 {
				p = Critical
			} else if i%2 == 0 {
				p = Normal
			}
			r.offered[p]++
			release := func() {}
			if s != nil {
				var ok bool
				if release, ok = s.Admit(p); !ok {
					r.shed[p]++
					continue
				}
			}
			queue = append(queue, request{now, p, release})
		}
		maxQueue = max(maxQueue, len(queue))
		n := min(perTick, len(queue))
		for _, q := range queue[:n] {
			if now-q.arrived <= deadline {
				r.good[q.prio]++
			} else {
				r.wasted[q.prio]++ // served, but nobody is listening
			}
			q.release()
		}
		queue = queue[n:]
	}
	return r, maxQueue
}

func sum(a [3]int) int { return a[0] + a[1] + a[2] }

func print(r report, q int) {
	fmt.Printf("  offered=%d answered-in-time=%d answered-too-late=%d shed=%d max queue=%d\n",
		sum(r.offered), sum(r.good), sum(r.wasted), sum(r.shed), q)
	for _, p := range []Priority{Critical, Normal, Background} {
		fmt.Printf("    %-10s %4d/%4d succeeded\n", [...]string{"background", "normal", "critical"}[p], r.good[p], r.offered[p])
	}
}

func main() {
	fmt.Println("== WITHOUT load shedding: accept everything ==")
	print(simulate(nil))
	fmt.Println("\n== WITH priority load shedding (at most 20 admitted) ==")
	print(simulate(NewShedder(2 * perTick)))
}
