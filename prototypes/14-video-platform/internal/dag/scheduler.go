// Package dag runs a directed acyclic graph of tasks. A task may run as soon as
// everything it depends on has finished, so independent branches run in
// parallel. This is the chapter's "resource manager": a priority queue of ready
// tasks, a pool of workers, and a record of what is running.
package dag

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"prototypes/14-video-platform/internal/pqueue"
)

type Task struct {
	Name     string
	Priority int // higher runs first among ready tasks
	Deps     []string
	Run      func() error
}

type Scheduler struct {
	Workers     int
	MaxAttempts int
	Backoff     time.Duration // first retry delay, doubled each time
	// Permanent reports errors that retrying cannot fix.
	Permanent func(error) bool
	// Fault, if set, is asked before each attempt (fault injection).
	Fault func(task string, attempt int) error
}

type Report struct {
	Attempts, Retries, Done, Skipped int
	MaxParallel                      int
	Order                            []string // completion order
	Took                             time.Duration
}

type job struct {
	task    *Task
	attempt int
}

type result struct {
	job
	err error
}

// Run executes the graph. Finished tasks keep their output (it is in temporary
// storage), so a retry repeats only the failed task, not the whole video.
func (s Scheduler) Run(tasks []Task) (Report, error) {
	var rep Report
	byName := map[string]*Task{}
	waiting := map[string]int{}       // unfinished dependencies per task
	children := map[string][]string{} // reverse edges
	for i := range tasks {
		t := &tasks[i]
		byName[t.Name] = t
		waiting[t.Name] = len(t.Deps)
		for _, d := range t.Deps {
			children[d] = append(children[d], t.Name)
		}
	}
	for d := range children {
		if byName[d] == nil {
			return rep, fmt.Errorf("unknown dependency %q", d)
		}
	}

	seq := map[string]int{}
	ready := pqueue.New(func(a, b *Task) bool {
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		return seq[a.Name] < seq[b.Name] // FIFO among equals
	})
	push := func(t *Task) { seq[t.Name] = len(seq); ready.Push(t) }
	for i := range tasks {
		if len(tasks[i].Deps) == 0 {
			push(&tasks[i])
		}
	}

	start := time.Now()
	results := make(chan result)
	jobs := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < s.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if j.attempt > 1 {
					time.Sleep(backoff(s.Backoff, j.attempt-1))
				}
				var err error
				if s.Fault != nil {
					err = s.Fault(j.task.Name, j.attempt)
				}
				if err == nil {
					err = j.task.Run()
				}
				results <- result{j, err}
			}
		}()
	}

	attempts := map[string]int{}
	running := 0
	var failure error
	for {
		if failure == nil && running < s.Workers {
			if t, ok := ready.Pop(); ok {
				attempts[t.Name]++
				jobs <- job{t, attempts[t.Name]} // a worker is idle
				running++
				rep.Attempts++
				rep.MaxParallel = max(rep.MaxParallel, running)
				continue
			}
		}
		if running == 0 {
			break
		}
		r := <-results
		running--
		name := r.task.Name
		switch {
		case r.err == nil:
			rep.Done++
			rep.Order = append(rep.Order, name)
			for _, c := range children[name] {
				if waiting[c]--; waiting[c] == 0 {
					push(byName[c])
				}
			}
		case s.Permanent != nil && s.Permanent(r.err):
			failure = fmt.Errorf("task %s: %w (not retried)", name, r.err)
		case r.attempt >= s.MaxAttempts:
			failure = fmt.Errorf("task %s: gave up after %d attempts: %w", name, r.attempt, r.err)
		default:
			rep.Retries++
			push(r.task)
		}
	}
	close(jobs)
	wg.Wait()
	rep.Skipped = len(tasks) - rep.Done
	rep.Took = time.Since(start)
	if failure == nil && rep.Done != len(tasks) {
		failure = errors.New("dependency cycle: some tasks never became ready")
	}
	return rep, failure
}

// backoff is exponential with jitter. Doubling gives a struggling dependency
// time to recover; randomness stops many workers retrying in lock step.
func backoff(base time.Duration, retry int) time.Duration {
	d := base << min(retry-1, 6)
	return d/2 + rand.N(d/2+1)
}
