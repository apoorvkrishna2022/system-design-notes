// Package gcounter shows the multi data center option of chapter 4: checking
// one global counter would add a cross-region round trip to every request, so
// count locally and share counts in the background, accepting some overshoot
// (eventual consistency).
package gcounter

// Counter keeps one slot per data center and a region only increments its own.
// Merging takes the maximum per slot, so syncs can be repeated or reordered
// safely. This structure is a "G-counter" CRDT.
type Counter struct {
	slot   int
	counts []int
}

// New returns the replicas for n data centers.
func New(n int) []*Counter {
	cs := make([]*Counter, n)
	for i := range cs {
		cs[i] = &Counter{slot: i, counts: make([]int, n)}
	}
	return cs
}

func (c *Counter) Inc() { c.counts[c.slot]++ }

func (c *Counter) Total() (t int) {
	for _, v := range c.counts {
		t += v
	}
	return t
}

// Merge folds what another region knows into this one.
func (c *Counter) Merge(o *Counter) {
	for i := range c.counts {
		c.counts[i] = max(c.counts[i], o.counts[i])
	}
}

// Simulate sends requests round-robin to n regions that all enforce limit, and
// returns how many were accepted when they sync every syncEvery requests
// (0 = never).
func Simulate(n, limit, requests, syncEvery int) (accepted int) {
	regions := New(n)
	for i := 0; i < requests; i++ {
		if syncEvery > 0 && i%syncEvery == 0 {
			for _, a := range regions {
				for _, b := range regions {
					a.Merge(b)
				}
			}
		}
		if r := regions[i%n]; r.Total() < limit {
			r.Inc()
			accepted++
		}
	}
	return accepted
}
