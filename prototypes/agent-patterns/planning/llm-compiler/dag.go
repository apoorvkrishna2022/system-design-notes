// The "task fetching unit": runs a dependency graph, starting every task as
// soon as the tasks it needs have finished.
package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Task is one node. An argument "$2" means "the output of task 2"; every such
// reference is also a dependency.
type Task struct {
	ID   int      `json:"id"`
	Tool string   `json:"tool"`
	Args []string `json:"args"`
	Deps []int    `json:"deps"`
}

type Result struct {
	Output  string
	Err     error
	Skipped bool
	Took    time.Duration
}

const (
	maxTasks    = 10
	maxParallel = 4
)

var ref = regexp.MustCompile(`^\$(\d+)$`)

// Validate rejects graphs that cannot be scheduled, before running anything:
// duplicate ids, unknown or undeclared dependencies and cycles.
func Validate(tasks []Task) error {
	if len(tasks) == 0 || len(tasks) > maxTasks {
		return fmt.Errorf("need 1 to %d tasks, got %d", maxTasks, len(tasks))
	}
	byID := map[int]Task{}
	for _, t := range tasks {
		if _, dup := byID[t.ID]; dup {
			return fmt.Errorf("task %d appears twice", t.ID)
		}
		byID[t.ID] = t
	}
	for _, t := range tasks {
		declared := map[string]bool{}
		for _, d := range t.Deps {
			if _, ok := byID[d]; !ok {
				return fmt.Errorf("task %d depends on missing task %d", t.ID, d)
			}
			declared[fmt.Sprintf("$%d", d)] = true
		}
		for _, a := range t.Args {
			if strings.HasPrefix(a, "$") && (!ref.MatchString(a) || !declared[a]) {
				return fmt.Errorf("task %d uses %s without depending on it", t.ID, a)
			}
		}
	}
	// Depth-first search; meeting a node that is still on the stack is a cycle.
	const onStack, finished = 1, 2
	state := map[int]int{}
	var visit func(int) error
	visit = func(id int) error {
		switch state[id] {
		case onStack:
			return fmt.Errorf("dependency cycle through task %d", id)
		case finished:
			return nil
		}
		state[id] = onStack
		for _, d := range byID[id].Deps {
			if err := visit(d); err != nil {
				return err
			}
		}
		state[id] = finished
		return nil
	}
	for _, t := range tasks {
		if err := visit(t.ID); err != nil {
			return err
		}
	}
	return nil
}

// Schedule runs a validated graph. Only this goroutine touches the maps; the
// workers communicate over one channel, so no lock is needed.
func Schedule(ctx context.Context, tasks []Task, run func(context.Context, string, []string) (string, error)) map[int]Result {
	results := map[int]Result{}
	waiting := map[int]int{}       // id -> unfinished dependencies
	dependents := map[int][]Task{} // id -> tasks waiting for it
	var ready []Task
	for _, t := range tasks {
		waiting[t.ID] = len(t.Deps)
		for _, d := range t.Deps {
			dependents[d] = append(dependents[d], t)
		}
		if len(t.Deps) == 0 {
			ready = append(ready, t)
		}
	}
	type done struct {
		t Task
		r Result
	}
	ch := make(chan done)
	running := 0
	finish := func(t Task, r Result) {
		results[t.ID] = r
		for _, next := range dependents[t.ID] {
			if waiting[next.ID]--; waiting[next.ID] == 0 {
				ready = append(ready, next)
			}
		}
	}
	for len(results) < len(tasks) {
		for len(ready) > 0 && running < maxParallel {
			t := ready[0]
			ready = ready[1:]
			in := make([]string, len(t.Args))
			var blocked error
			for i, a := range t.Args {
				in[i] = a
				if m := ref.FindStringSubmatch(a); m != nil {
					var id int
					fmt.Sscan(m[1], &id)
					in[i] = results[id].Output
				}
			}
			for _, d := range t.Deps {
				if results[d].Err != nil {
					blocked = fmt.Errorf("skipped: task %d failed", d)
				}
			}
			if blocked == nil {
				blocked = ctx.Err()
			}
			if blocked != nil { // never run on missing input
				finish(t, Result{Err: blocked, Skipped: true})
				continue
			}
			running++
			go func() {
				start := time.Now()
				out, err := run(ctx, t.Tool, in)
				ch <- done{t, Result{Output: out, Err: err, Took: time.Since(start)}}
			}()
		}
		if running == 0 {
			if len(ready) == 0 && len(results) < len(tasks) {
				// Unreachable after Validate; guards against hanging.
				for _, t := range tasks {
					if _, ok := results[t.ID]; !ok {
						results[t.ID] = Result{Err: errors.New("never became ready"), Skipped: true}
					}
				}
			}
			continue
		}
		d := <-ch
		running--
		finish(d.t, d.r)
	}
	return results
}
