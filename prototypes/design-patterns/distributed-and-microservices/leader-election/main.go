// Leader election: exactly one of three billing workers should charge
// subscriptions.
package main

import (
	"fmt"
	"time"
)

func main() {
	ws := []*Worker{{ID: "w1", Alive: true}, {ID: "w2", Alive: true}, {ID: "w3", Alive: true}}
	fmt.Println("WITHOUT election every replica runs the job: each customer is charged", len(ws), "times.")

	fmt.Println("WITH a lease (ttl 3s, one tick per second):")
	repo, now := &LeaseRepository{}, time.Unix(0, 0)
	for s := range 10 {
		if s == 3 {
			ws[0].Alive = false
			fmt.Println("   -- w1 crashes --")
		}
		if s == 8 {
			ws[0].Alive = true
			fmt.Println("   -- w1 returns --")
		}
		l := Tick(ws, repo, now.Add(time.Duration(s)*time.Second), 3*time.Second)
		if l.Holder == "" {
			fmt.Printf("   t=%ds no leader (old lease not yet expired)\n", s)
		} else {
			fmt.Printf("   t=%ds leader=%s term=%d\n", s, l.Holder, l.Term)
		}
	}
	for _, w := range ws {
		fmt.Printf("   %s ran the job %d times\n", w.ID, w.Runs)
	}
}
