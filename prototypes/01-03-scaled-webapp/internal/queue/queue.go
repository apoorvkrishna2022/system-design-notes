// Package queue is an in-memory message broker.
package queue

import (
	"sync"
	"time"
)

// Queue is a small message broker (stands in for SQS / RabbitMQ) with
// at-least-once delivery: a received message is only hidden, not removed,
// until the consumer acks it. A consumer that crashes never acks, so the
// message becomes visible again. After maxAttempts it goes to a dead-letter
// list instead of looping forever.
type Queue struct {
	mu          sync.Mutex
	ready       []*Message
	unacked     map[int]*Message
	dead        []*Message
	nextID      int
	visibility  time.Duration
	maxAttempts int
}

type Message struct {
	ID       int
	Body     string
	Attempts int
	deadline time.Time
}

func New(visibility time.Duration, maxAttempts int) *Queue {
	return &Queue{visibility: visibility, maxAttempts: maxAttempts, unacked: map[int]*Message{}}
}

func (q *Queue) Publish(body string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.nextID++
	q.ready = append(q.ready, &Message{ID: q.nextID, Body: body})
}

// Receive hands out the next message, or false if none is visible.
func (q *Queue) Receive() (Message, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	for id, m := range q.unacked { // redeliver timed-out messages
		if now.After(m.deadline) {
			delete(q.unacked, id)
			q.requeueLocked(m)
		}
	}
	if len(q.ready) == 0 {
		return Message{}, false
	}
	m := q.ready[0]
	q.ready = q.ready[1:]
	m.Attempts++
	m.deadline = now.Add(q.visibility)
	q.unacked[m.ID] = m
	return *m, true
}

func (q *Queue) requeueLocked(m *Message) {
	if m.Attempts >= q.maxAttempts {
		q.dead = append(q.dead, m)
		return
	}
	q.ready = append(q.ready, m)
}

func (q *Queue) Ack(id int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.unacked, id)
}

// Depth returns waiting+unacked and dead-lettered counts. A growing depth
// means you need more workers: the key autoscaling signal for a queue.
func (q *Queue) Depth() (pending, dead int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.ready) + len(q.unacked), len(q.dead)
}

// Worker consumes until stop is closed. handle returns false to simulate a
// crash before acking.
func (q *Queue) Worker(stop <-chan struct{}, handle func(Message) bool) {
	for {
		select {
		case <-stop:
			return
		default:
		}
		m, ok := q.Receive()
		if !ok {
			time.Sleep(2 * time.Millisecond)
			continue
		}
		if handle(m) {
			q.Ack(m.ID)
		}
	}
}
