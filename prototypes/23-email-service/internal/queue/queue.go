// Package queue is a durable delay queue with retries (Kafka/SQS plus a mail
// server's retry scheduler). Items wait in a min-heap ordered by next attempt
// time. A journal on disk records each item and its completion, so queued work
// survives a restart. Delivery is "at least once".
package queue

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

type Item[T any] struct {
	ID       string    `json:"id"`
	Payload  T         `json:"payload"`
	Attempts int       `json:"-"`
	NextAt   time.Time `json:"-"`
}

type entry[T any] struct {
	Add  *Item[T] `json:"add,omitempty"`
	Done string   `json:"done,omitempty"`
}

type Queue[T any] struct {
	mu       sync.Mutex
	heap     minHeap[T]
	inflight int
	journal  *os.File
	wake     chan struct{}
	quit     chan struct{}
	wg       sync.WaitGroup
	Policy   Policy
}

// Open replays the journal: items added but never completed are pending.
// (The journal only grows; a real queue truncates consumed segments.)
func Open[T any](path string, policy Policy) (*Queue[T], error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	pending := map[string]*Item[T]{}
	r := bufio.NewReader(f)
	var good int64
	for {
		line, err := r.ReadBytes('\n')
		var e entry[T]
		if err != nil || json.Unmarshal(line, &e) != nil {
			break
		}
		if e.Add != nil {
			pending[e.Add.ID] = e.Add
		}
		delete(pending, e.Done)
		good += int64(len(line))
	}
	if err := f.Truncate(good); err != nil {
		return nil, err
	}
	if _, err := f.Seek(good, io.SeekStart); err != nil {
		return nil, err
	}
	q := &Queue[T]{journal: f, Policy: policy, wake: make(chan struct{}, 1), quit: make(chan struct{})}
	for _, it := range pending {
		q.heap.push(it)
	}
	return q, nil
}

func (q *Queue[T]) log(e entry[T]) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if _, err := q.journal.Write(append(b, '\n')); err != nil {
		return err
	}
	return q.journal.Sync() // only now may the producer be told "accepted"
}

func (q *Queue[T]) Enqueue(id string, payload T) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	it := &Item[T]{ID: id, Payload: payload}
	if err := q.log(entry[T]{Add: it}); err != nil {
		return err
	}
	it.NextAt = time.Now()
	q.heap.push(it)
	q.signal()
	return nil
}

func (q *Queue[T]) signal() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

// Start runs workers. handle returns nil when the item is finished and an error
// to have it retried later.
func (q *Queue[T]) Start(workers int, handle func(Item[T]) error) {
	for range workers {
		q.wg.Add(1)
		go func() {
			defer q.wg.Done()
			for {
				it := q.take()
				if it == nil {
					return
				}
				it.Attempts++
				err := handle(*it)
				q.mu.Lock()
				q.inflight--
				if err == nil {
					_ = q.log(entry[T]{Done: it.ID}) // if lost, redelivered and deduplicated
				} else {
					it.NextAt = time.Now().Add(q.Policy.Delay(it.Attempts))
					q.heap.push(it)
					q.signal()
				}
				q.mu.Unlock()
			}
		}()
	}
}

// take sleeps until the earliest item is due, or a new one arrives.
func (q *Queue[T]) take() *Item[T] {
	for {
		q.mu.Lock()
		wait := time.Hour
		if len(q.heap) > 0 {
			if wait = time.Until(q.heap[0].NextAt); wait <= 0 {
				it := q.heap.pop()
				q.inflight++
				if len(q.heap) > 0 {
					q.signal() // let another worker look too
				}
				q.mu.Unlock()
				return it
			}
		}
		q.mu.Unlock()
		select {
		case <-q.quit:
			return nil
		case <-q.wake:
		case <-time.After(wait):
		}
	}
}

// Depth (waiting + being worked on) is the metric the chapter says to watch.
func (q *Queue[T]) Depth() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.heap) + q.inflight
}

func (q *Queue[T]) Close() {
	close(q.quit)
	q.wg.Wait()
	q.journal.Close()
}
