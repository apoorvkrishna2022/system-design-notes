// Package repository stores the review queue and the golden labels.
package repository

import (
	"slices"
	"sync"
	"time"

	"prototypes/agent-patterns/evals/human-review-queue/internal/domain"
	"prototypes/agent-patterns/evals/human-review-queue/internal/pqueue"
)

// Queue hands tasks to reviewers. Time is passed in so that lease expiry can be
// shown and tested without sleeping.
type Queue interface {
	Add(t domain.Task)
	Lease(reviewer string, now time.Time) (domain.Lease, error)
	// Submit records a label. done is true once the task has all it needs, and
	// labels then holds them.
	Submit(token uint64, l domain.Label, now time.Time) (done bool, labels []domain.Label, err error)
	// Stats reports waiting, leased and dead-lettered task counts.
	Stats() (waiting, leased, dead int)
}

// maxExpiries stops a task that nobody finishes from circulating forever.
const maxExpiries = 3

type entry struct {
	task     domain.Task
	seq      int // arrival order, breaks priority ties: oldest first
	labels   []domain.Label
	expiries int
}

type leased struct {
	e        *entry
	reviewer string
	deadline time.Time
}

// MemoryQueue is the in-process stand-in for a database table with row locks.
type MemoryQueue struct {
	mu      sync.Mutex
	ttl     time.Duration
	waiting *pqueue.Heap[*entry]
	leases  map[uint64]leased
	dead    []domain.Task
	seq     int
	token   uint64
}

// NewMemoryQueue creates a queue whose leases last ttl.
func NewMemoryQueue(ttl time.Duration) *MemoryQueue {
	return &MemoryQueue{ttl: ttl, leases: map[uint64]leased{}, waiting: pqueue.New(func(a, b *entry) bool {
		if a.task.Priority != b.task.Priority {
			return a.task.Priority > b.task.Priority
		}
		return a.seq < b.seq
	})}
}

// Add implements Queue.
func (q *MemoryQueue) Add(t domain.Task) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.seq++
	t.Needed = max(t.Needed, 1)
	q.waiting.Push(&entry{task: t, seq: q.seq})
}

// reap returns expired leases to the queue. Doing it lazily, on the next
// request, avoids a background timer. Tokens are visited in order so that the
// result does not depend on map iteration.
func (q *MemoryQueue) reap(now time.Time) {
	var expired []uint64
	for tok, l := range q.leases {
		if !now.Before(l.deadline) {
			expired = append(expired, tok)
		}
	}
	slices.Sort(expired)
	for _, tok := range expired {
		e := q.leases[tok].e
		delete(q.leases, tok)
		if e.expiries++; e.expiries >= maxExpiries {
			q.dead = append(q.dead, e.task)
			continue
		}
		q.waiting.Push(e)
	}
}

// Lease implements Queue. A reviewer never gets a task they already labelled:
// a second opinion from the same person is not a second opinion.
func (q *MemoryQueue) Lease(reviewer string, now time.Time) (domain.Lease, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.reap(now)
	var skipped []*entry
	defer func() {
		for _, e := range skipped {
			q.waiting.Push(e)
		}
	}()
	for {
		e, ok := q.waiting.Pop()
		if !ok {
			return domain.Lease{}, domain.ErrEmpty
		}
		if slices.ContainsFunc(e.labels, func(l domain.Label) bool { return l.Reviewer == reviewer }) {
			skipped = append(skipped, e)
			continue
		}
		q.token++ // a fresh token per lease fences off the previous holder
		l := leased{e, reviewer, now.Add(q.ttl)}
		q.leases[q.token] = l
		return domain.Lease{Token: q.token, Task: e.task, Deadline: l.deadline}, nil
	}
}

// Submit implements Queue.
func (q *MemoryQueue) Submit(token uint64, label domain.Label, now time.Time) (bool, []domain.Label, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.reap(now)
	l, ok := q.leases[token]
	if !ok || l.reviewer != label.Reviewer {
		return false, nil, domain.ErrStaleLease
	}
	delete(q.leases, token)
	l.e.labels = append(l.e.labels, label)
	if len(l.e.labels) < l.e.task.Needed {
		q.waiting.Push(l.e)
		return false, nil, nil
	}
	return true, slices.Clone(l.e.labels), nil
}

// Stats implements Queue.
func (q *MemoryQueue) Stats() (int, int, int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.waiting.Len(), len(q.leases), len(q.dead)
}
