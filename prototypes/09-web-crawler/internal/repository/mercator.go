package repository

// The URL frontier in the Mercator design (chapter 9).
//
//	Add -> prioritizer -> front queues F1..Fn   (WHAT is important)
//	                          | biased pick, only when a back queue is free
//	                      back queues B1..Bm    (one host each: politeness)
//	                          |
//	                      heap ordered by "earliest time this host may be hit"
//
// A back queue is taken off the heap while a worker is using it, so a host can
// never have two requests in flight, and it returns with a later timestamp, so
// requests are spaced out. Workers never sleep on one host while others wait.

import (
	"context"
	"math/rand/v2"
	"sync"
	"time"

	"prototypes/09-web-crawler/internal/domain"
	"prototypes/09-web-crawler/internal/heap"
	"prototypes/09-web-crawler/internal/queue"
)

type backQueue struct {
	host string
	q    queue.Queue[domain.Task]
}

type ready struct {
	at time.Time
	bq *backQueue
}

// Mercator implements Frontier.
type Mercator struct {
	mu       sync.Mutex
	front    []queue.Queue[domain.Task]
	weights  []int
	table    map[string]*backQueue // host -> back queue
	heap     *heap.Heap[ready]
	free     int                    // back queues not assigned to a host
	nextAt   map[string]time.Time   // survives a queue being emptied and reassigned
	inflight map[string]domain.Task // by host
	changed  chan struct{}          // closed and replaced to wake waiting workers
	rng      *rand.Rand
}

// NewMercator uses three priority levels. About three back queues per worker
// means there is nearly always a host ready.
func NewMercator(backQueues int) *Mercator {
	return &Mercator{
		front: make([]queue.Queue[domain.Task], 3), weights: []int{6, 3, 1},
		table: map[string]*backQueue{}, free: backQueues,
		heap:     heap.New(func(a, b ready) bool { return a.at.Before(b.at) }),
		nextAt:   map[string]time.Time{},
		inflight: map[string]domain.Task{},
		changed:  make(chan struct{}),
		rng:      rand.New(rand.NewPCG(1, 2)),
	}
}

func (f *Mercator) wake() {
	close(f.changed)
	f.changed = make(chan struct{})
}

// Add puts a URL in the front queue for its priority.
func (f *Mercator) Add(t domain.Task) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.front[min(max(t.Priority, 0), len(f.front)-1)].Push(t)
	f.wake()
}

// pickFront chooses a non-empty front queue at random, weighted towards high
// priority. Random rather than strict order, so low priority never starves.
func (f *Mercator) pickFront() *queue.Queue[domain.Task] {
	total := 0
	for i := range f.front {
		if f.front[i].Len() > 0 {
			total += f.weights[i]
		}
	}
	if total == 0 {
		return nil
	}
	r := f.rng.IntN(total)
	for i := range f.front {
		if f.front[i].Len() == 0 {
			continue
		}
		if r < f.weights[i] {
			return &f.front[i]
		}
		r -= f.weights[i]
	}
	return nil
}

// refill moves URLs from the front queues until every back queue has a host.
func (f *Mercator) refill() {
	for f.free > 0 {
		q := f.pickFront()
		if q == nil {
			return
		}
		t := q.Pop()
		if bq := f.table[t.Host]; bq != nil {
			bq.q.Push(t) // the host already has its queue; keep looking
			continue
		}
		bq := &backQueue{host: t.Host}
		bq.q.Push(t)
		f.table[t.Host] = bq
		f.free--
		f.heap.Push(ready{f.nextAt[t.Host], bq})
	}
}

func (f *Mercator) Next(ctx context.Context) (domain.Task, bool) {
	for ctx.Err() == nil {
		f.mu.Lock()
		f.refill()
		var wait <-chan time.Time
		if f.heap.Len() > 0 {
			if d := time.Until(f.heap.Peek().at); d > 0 {
				wait = time.After(d)
			} else {
				bq := f.heap.Pop().bq
				t := bq.q.Pop()
				f.inflight[t.Host] = t
				f.mu.Unlock()
				return t, true
			}
		} else if len(f.inflight) == 0 {
			f.mu.Unlock()
			break // refill found nothing: the crawl is done
		}
		changed := f.changed
		f.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-wait:
		case <-changed:
		}
	}
	return domain.Task{}, false
}

func (f *Mercator) Done(t domain.Task, delay time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.inflight, t.Host)
	at := time.Now().Add(delay)
	f.nextAt[t.Host] = at
	bq := f.table[t.Host]
	if bq.q.Len() > 0 {
		f.heap.Push(ready{at, bq})
	} else {
		delete(f.table, t.Host) // give the back queue to another host
		f.free++
	}
	f.wake()
}

func (f *Mercator) Pending() []domain.Task {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []domain.Task
	for _, t := range f.inflight {
		out = append(out, t)
	}
	add := func(q *queue.Queue[domain.Task]) {
		for i := 0; i < q.Len(); i++ {
			out = append(out, q.At(i))
		}
	}
	for _, bq := range f.table {
		add(&bq.q)
	}
	for p := range f.front {
		add(&f.front[p])
	}
	return out
}
