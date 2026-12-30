// Package sim is a virtual clock and scheduler.
package sim

// The whole demo runs on a virtual clock: retries, webhooks and timeouts are
// jobs in a priority queue ordered by due time. "Waiting 30 seconds" just moves
// the clock forward, so runs are instant and reproducible. In production these
// are real timers and delayed queues (e.g. SQS delay, Kafka retry topics).

import "time"

type job struct {
	due time.Duration
	seq int // tie-break so that equal due times run in scheduling order
	fn  func()
}

// Sim is a tiny discrete-event scheduler built on a hand-written binary heap.
type Sim struct {
	now  time.Duration
	seq  int
	heap []job
}

// Now returns the current virtual time.
func (s *Sim) Now() time.Duration { return s.now }

// After schedules fn to run d from now.
func (s *Sim) After(d time.Duration, fn func()) {
	s.seq++
	s.heap = append(s.heap, job{s.now + d, s.seq, fn})
	s.up(len(s.heap) - 1)
}

// less orders jobs by (due, seq).
func (s *Sim) less(i, j int) bool {
	a, b := s.heap[i], s.heap[j]
	return a.due < b.due || (a.due == b.due && a.seq < b.seq)
}

// up restores the heap property after appending: a child that is smaller than
// its parent (index (i-1)/2) swaps upward.
func (s *Sim) up(i int) {
	for i > 0 && s.less(i, (i-1)/2) {
		s.heap[i], s.heap[(i-1)/2] = s.heap[(i-1)/2], s.heap[i]
		i = (i - 1) / 2
	}
}

// pop removes the earliest job: move the last element to the root and sift down.
func (s *Sim) pop() job {
	top := s.heap[0]
	last := len(s.heap) - 1
	s.heap[0] = s.heap[last]
	s.heap = s.heap[:last]
	for i := 0; ; {
		min := i
		for c := 2*i + 1; c <= 2*i+2 && c < len(s.heap); c++ {
			if s.less(c, min) {
				min = c
			}
		}
		if min == i {
			return top
		}
		s.heap[i], s.heap[min] = s.heap[min], s.heap[i]
		i = min
	}
}

// RunUntil executes every job due at or before t.
func (s *Sim) RunUntil(t time.Duration) {
	for len(s.heap) > 0 && s.heap[0].due <= t {
		j := s.pop()
		s.now = j.due
		j.fn()
	}
	if t > s.now {
		s.now = t
	}
}

// Drain runs until nothing is left to do.
func (s *Sim) Drain() {
	for len(s.heap) > 0 {
		s.RunUntil(s.heap[0].due)
	}
}
