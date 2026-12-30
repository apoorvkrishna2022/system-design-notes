package repository

// The BAD frontier: one queue, no priorities, no per-host limits. Pages link
// mostly to their own site, so neighbouring entries share a host and all the
// workers hit that host at once.

import (
	"context"
	"sync"
	"time"

	"prototypes/09-web-crawler/internal/domain"
	"prototypes/09-web-crawler/internal/queue"
)

// FIFO implements Frontier.
type FIFO struct {
	mu       sync.Mutex
	q        queue.Queue[domain.Task]
	inflight map[string]domain.Task // by URL
	changed  chan struct{}
}

func NewFIFO() *FIFO {
	return &FIFO{inflight: map[string]domain.Task{}, changed: make(chan struct{})}
}

func (f *FIFO) wake() {
	close(f.changed)
	f.changed = make(chan struct{})
}

func (f *FIFO) Add(t domain.Task) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.q.Push(t)
	f.wake()
}

func (f *FIFO) Next(ctx context.Context) (domain.Task, bool) {
	for ctx.Err() == nil {
		f.mu.Lock()
		if f.q.Len() > 0 {
			t := f.q.Pop()
			f.inflight[t.URL] = t
			f.mu.Unlock()
			return t, true
		}
		idle, changed := len(f.inflight) == 0, f.changed
		f.mu.Unlock()
		if idle {
			break
		}
		select {
		case <-ctx.Done():
		case <-changed:
		}
	}
	return domain.Task{}, false
}

func (f *FIFO) Done(t domain.Task, _ time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.inflight, t.URL)
	f.wake()
}

func (f *FIFO) Pending() []domain.Task {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []domain.Task
	for _, t := range f.inflight {
		out = append(out, t)
	}
	for i := 0; i < f.q.Len(); i++ {
		out = append(out, f.q.At(i))
	}
	return out
}
