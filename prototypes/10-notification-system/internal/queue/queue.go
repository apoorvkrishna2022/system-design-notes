// The message queue (stands for Kafka / RabbitMQ / SQS).
//
// The notification server only has to drop a Delivery here and return; workers
// pull at whatever pace the third-party provider can take. That decoupling is
// the whole point of the "improved design" in the chapter.
//
// This queue lives in memory, so it loses everything if the process dies. We
// accept that on purpose: the durable truth is the notification log (log.go),
// and the queue can always be rebuilt from it.
package queue

import (
	"context"
	"sync"
	"time"

	"prototypes/10-notification-system/internal/domain"
)

type delayed struct {
	due time.Time
	d   domain.Delivery
}

type Queue struct {
	mu      sync.Mutex
	ready   []domain.Delivery // FIFO of work that can be done now
	delayed *MinHeap[delayed]
	wake    chan struct{} // closed and replaced whenever something changes
}

func NewQueue() *Queue {
	return &Queue{
		delayed: NewMinHeap(func(a, b delayed) bool { return a.due.Before(b.due) }),
		wake:    make(chan struct{}),
	}
}

// broadcast wakes every waiting consumer. Caller holds q.mu.
func (q *Queue) broadcast() {
	close(q.wake)
	q.wake = make(chan struct{})
}

func (q *Queue) Publish(d domain.Delivery) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.ready = append(q.ready, d)
	q.broadcast()
}

// PublishAfter schedules a retry. The worker is not blocked while we wait: the
// message sits in the heap, ordered by the time it becomes due.
func (q *Queue) PublishAfter(d domain.Delivery, delay time.Duration) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.delayed.Push(delayed{due: time.Now().Add(delay), d: d})
	q.broadcast()
}

// Consume blocks until a delivery is available or ctx is cancelled.
func (q *Queue) Consume(ctx context.Context) (domain.Delivery, bool) {
	for {
		if ctx.Err() != nil {
			return domain.Delivery{}, false
		}
		q.mu.Lock()
		now := time.Now()
		// Promote every retry whose time has come.
		for {
			top, ok := q.delayed.Peek()
			if !ok || top.due.After(now) {
				break
			}
			q.delayed.Pop()
			q.ready = append(q.ready, top.d)
		}
		if len(q.ready) > 0 {
			d := q.ready[0]
			q.ready = q.ready[1:]
			q.mu.Unlock()
			return d, true
		}
		wake := q.wake
		var timer <-chan time.Time
		if top, ok := q.delayed.Peek(); ok {
			timer = time.After(top.due.Sub(now))
		}
		q.mu.Unlock()
		select {
		case <-wake:
		case <-timer:
		case <-ctx.Done():
			return domain.Delivery{}, false
		}
	}
}

// Depth is the number to monitor: if it keeps growing, add workers.
func (q *Queue) Depth() (ready, waitingRetry int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.ready), q.delayed.Len()
}
