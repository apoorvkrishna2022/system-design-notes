// Package queue sits between collectors and the database (Kafka in production;
// the chapter 19 prototype shows how one works inside). A message stays until
// the consumer has handled it and advanced its offset, so a database outage
// causes delay instead of loss. Partitioning by series keeps each series in
// order.
package queue

import (
	"errors"
	"sync"

	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/hashring"
)

type Queue struct {
	mu     sync.Mutex
	parts  [][]domain.LabeledSample
	offset []int // first unconsumed message per partition
}

func New(partitions int) *Queue {
	return &Queue{parts: make([][]domain.LabeledSample, partitions), offset: make([]int, partitions)}
}

func (q *Queue) Publish(s domain.LabeledSample) {
	q.mu.Lock()
	defer q.mu.Unlock()
	p := int(hashring.Hash(s.Labels.String())) % len(q.parts)
	q.parts[p] = append(q.parts[p], s)
}

// Lag is what you monitor to decide whether to add consumers.
func (q *Queue) Lag() (n int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.parts {
		n += len(q.parts[i]) - q.offset[i]
	}
	return n
}

// Drain hands messages to write. It stops without advancing when the database
// is down; any other error marks a bad message, which is reported and skipped.
func (q *Queue) Drain(write func(domain.LabeledSample) error) (written int, err error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for p := range q.parts {
		for ; q.offset[p] < len(q.parts[p]); q.offset[p]++ {
			switch e := write(q.parts[p][q.offset[p]]); {
			case e == nil:
				written++
			case errors.Is(e, domain.ErrDown):
				return written, e
			default:
				err = e
			}
		}
		q.parts[p], q.offset[p] = nil, 0
	}
	return written, err
}
