package main

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrPoolClosed = errors.New("pool closed")
	ErrQueueFull  = errors.New("queue full")
)

// Job is one unit of work, e.g. "resize this uploaded image".
type Job func() error

// Pool runs jobs on a fixed number of goroutines. The fixed number is the
// whole point: memory and downstream load stay bounded however fast jobs
// arrive.
type Pool struct {
	jobs chan Job
	wg   sync.WaitGroup

	mu     sync.RWMutex // guards closed, so Submit never sends on a closed channel
	closed bool

	errMu  sync.Mutex
	errors []error
}

func NewPool(workers, queueSize int) *Pool {
	p := &Pool{jobs: make(chan Job, queueSize)}
	for range workers {
		p.wg.Go(func() {
			// range ends only after the channel is closed AND drained.
			for job := range p.jobs {
				p.run(job)
			}
		})
	}
	return p
}

// run isolates a job: one bad upload must not take the whole worker down.
func (p *Pool) run(job Job) {
	defer func() {
		if r := recover(); r != nil {
			p.record(fmt.Errorf("job panicked: %v", r))
		}
	}()
	if err := job(); err != nil {
		p.record(err)
	}
}

func (p *Pool) record(err error) {
	p.errMu.Lock()
	defer p.errMu.Unlock()
	p.errors = append(p.errors, err)
}

// Submit never blocks. A full queue is reported to the caller, who can
// answer "429 try later" instead of piling up memory.
func (p *Pool) Submit(j Job) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return ErrPoolClosed
	}
	select {
	case p.jobs <- j:
		return nil
	default:
		return ErrQueueFull
	}
}

// Close stops intake, waits for queued jobs to finish and returns job errors.
func (p *Pool) Close() []error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.jobs)
	}
	p.mu.Unlock()
	p.wg.Wait()
	p.errMu.Lock()
	defer p.errMu.Unlock()
	return p.errors
}
