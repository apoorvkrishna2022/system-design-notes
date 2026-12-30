package main

import (
	"sync"
	"time"
)

// Job is one unit of work: make a thumbnail for one uploaded photo.
type Job struct {
	ID       string
	Attempts int
}

type lease struct {
	job      Job
	deadline time.Time
}

// Queue is a point-to-point queue with a visibility timeout, like Amazon SQS.
// Receiving does not delete a job; it hides it until Ack or until the lease
// expires. That is what makes a crashed worker harmless.
type Queue struct {
	mu         sync.Mutex
	ready      []Job
	inflight   map[uint64]lease
	nextLease  uint64
	visibility time.Duration
	now        func() time.Time
}

func NewQueue(visibility time.Duration, now func() time.Time) *Queue {
	return &Queue{inflight: map[uint64]lease{}, visibility: visibility, now: now}
}

func (q *Queue) Send(j Job) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.ready = append(q.ready, j)
}

// Receive hands each ready job to exactly one caller at a time.
func (q *Queue) Receive() (Job, uint64, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	for id, l := range q.inflight { // O(in-flight); a real broker keeps a timer heap
		if !now.Before(l.deadline) {
			delete(q.inflight, id)
			q.ready = append(q.ready, l.job)
		}
	}
	if len(q.ready) == 0 {
		return Job{}, 0, false
	}
	j := q.ready[0]
	q.ready = q.ready[1:]
	j.Attempts++
	q.nextLease++
	q.inflight[q.nextLease] = lease{j, now.Add(q.visibility)}
	return j, q.nextLease, true
}

// Ack deletes the job. It returns false if the lease already expired, which
// means another worker may be doing the same job: handlers must be idempotent.
func (q *Queue) Ack(leaseID uint64) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	l, ok := q.inflight[leaseID]
	if !ok || !q.now().Before(l.deadline) {
		return false
	}
	delete(q.inflight, leaseID)
	return true
}

// Len reports jobs not yet acknowledged.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.ready) + len(q.inflight)
}
