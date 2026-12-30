package service

// Click analytics pipeline (stands for Kafka plus a stream processor).
//
// The redirect must be fast, so it only drops an event into a bounded queue; a
// background consumer does the slow aggregation. When the queue is full we drop
// the event and count the drop: losing a statistic is better than delaying a
// redirect.

import (
	"sync"
	"time"

	"prototypes/08-url-shortener/internal/domain"
	"prototypes/08-url-shortener/internal/repository"
	"prototypes/08-url-shortener/internal/ringqueue"
)

type Analytics struct {
	mu       sync.Mutex
	notEmpty *sync.Cond // consumer sleeps here while the queue is empty
	idle     *sync.Cond // Flush sleeps here until everything is processed
	queue    *ringqueue.Queue[domain.Click]
	repo     repository.StatsRepository
	busy     bool
	closed   bool
	dropped  int
	cost     time.Duration // simulated time to write one event to the warehouse
}

func NewAnalytics(repo repository.StatsRepository, queueSize int, cost time.Duration) *Analytics {
	a := &Analytics{queue: ringqueue.New[domain.Click](queueSize), repo: repo, cost: cost}
	a.notEmpty, a.idle = sync.NewCond(&a.mu), sync.NewCond(&a.mu)
	go a.consume()
	return a
}

// Record never blocks on the consumer.
func (a *Analytics) Record(c domain.Click) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.queue.Push(c) {
		a.dropped++
		return
	}
	a.notEmpty.Signal()
}

func (a *Analytics) consume() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for {
		c, ok := a.queue.Pop()
		if !ok {
			a.idle.Broadcast()
			if a.closed {
				return
			}
			a.notEmpty.Wait() // releases the lock while sleeping
			continue
		}
		a.busy = true
		a.mu.Unlock()
		time.Sleep(a.cost) // slow work happens outside the lock
		a.repo.Apply(c)
		a.mu.Lock()
		a.busy = false
	}
}

// Flush waits until queued events are aggregated (for demos and tests).
func (a *Analytics) Flush() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for a.queue.Len() > 0 || a.busy {
		a.idle.Wait()
	}
}

// Stats returns the aggregate for one code and the total number of drops.
func (a *Analytics) Stats(code string) (domain.LinkStats, int) {
	a.mu.Lock()
	dropped := a.dropped
	a.mu.Unlock()
	return a.repo.Get(code), dropped
}

// Close drains the queue and stops the consumer.
func (a *Analytics) Close() {
	a.mu.Lock()
	a.closed = true
	a.notEmpty.Signal()
	a.mu.Unlock()
	a.Flush()
}
