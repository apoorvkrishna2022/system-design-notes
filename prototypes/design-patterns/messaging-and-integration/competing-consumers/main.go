// Competing consumers: a pool of thumbnail workers drains one queue.
package main

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

const work = 5 * time.Millisecond

// drain runs n workers that compete for jobs until the queue has nothing ready.
func drain(q *Queue, n int) (perWorker []int, finishOrder []string) {
	perWorker = make([]int, n)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := range n {
		wg.Go(func() {
			for {
				j, lease, ok := q.Receive()
				if !ok {
					return
				}
				d := work
				if j.ID == "photo-00" {
					d = 6 * work // one large photo
				}
				time.Sleep(d)
				q.Ack(lease)
				mu.Lock()
				perWorker[w]++
				finishOrder = append(finishOrder, j.ID)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return perWorker, finishOrder
}

func fill(q *Queue, n int) {
	for i := range n {
		q.Send(Job{ID: fmt.Sprintf("photo-%02d", i)})
	}
}

func main() {
	for _, n := range []int{1, 8} {
		label := "WITHOUT competing consumers (1 worker)"
		if n > 1 {
			label = fmt.Sprintf("WITH competing consumers (%d workers)", n)
		}
		q := NewQueue(time.Minute, time.Now)
		fill(q, 40)
		start := time.Now()
		per, order := drain(q, n)
		fmt.Printf("%s\n  40 jobs in %v, per worker %v\n", label, time.Since(start).Round(time.Millisecond), per)
		fmt.Printf("  first finished: %v, finished in send order: %v\n", order[:3], sort.StringsAreSorted(order))
	}

	fmt.Println("\nA worker crashes mid-job (simulated clock)")
	clock := time.Unix(0, 0)
	q := NewQueue(30*time.Second, func() time.Time { return clock })
	q.Send(Job{ID: "photo-99"})
	j, deadLease, _ := q.Receive()
	fmt.Printf("  worker A received %s and died without Ack\n", j.ID)
	_, _, ok := q.Receive()
	fmt.Printf("  t=0s  worker B sees a job: %v (hidden by the lease)\n", ok)
	clock = clock.Add(31 * time.Second)
	j, lease, ok := q.Receive()
	fmt.Printf("  t=31s worker B sees a job: %v, %s attempt %d\n", ok, j.ID, j.Attempts)
	fmt.Printf("  late Ack from A accepted: %v; Ack from B accepted: %v; left: %d\n",
		q.Ack(deadLease), q.Ack(lease), q.Len())
}
