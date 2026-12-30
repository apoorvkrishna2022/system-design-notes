// The task queue: a binary max-heap written by hand, with de-duplication and a
// cap, behind a repository interface.
package main

import (
	"errors"
	"strings"
)

type Task struct {
	Title    string `json:"title"`
	Priority int    `json:"priority"`
	seq      int    // insertion order breaks ties
}

var (
	ErrDuplicate = errors.New("task already seen")
	ErrFull      = errors.New("queue full")
)

// TaskRepository is the agent's backlog.
type TaskRepository interface {
	Add(Task) error
	Pop() (Task, bool)
	Pending() []Task
	Reprioritise(map[string]int)
}

const capacity = 6

type heapQueue struct {
	h    []Task
	seen map[string]bool // includes finished tasks, so work is not redone
	seq  int
}

func newQueue() *heapQueue { return &heapQueue{seen: map[string]bool{}} }

func norm(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

func (q *heapQueue) before(i, j int) bool {
	a, b := q.h[i], q.h[j]
	return a.Priority > b.Priority || a.Priority == b.Priority && a.seq < b.seq
}

// up moves a new leaf towards the root while it beats its parent.
func (q *heapQueue) up(i int) {
	for i > 0 && q.before(i, (i-1)/2) {
		q.h[i], q.h[(i-1)/2] = q.h[(i-1)/2], q.h[i]
		i = (i - 1) / 2
	}
}

// down sinks an item below the better of its children.
func (q *heapQueue) down(i int) {
	for {
		best := i
		for _, c := range []int{2*i + 1, 2*i + 2} {
			if c < len(q.h) && q.before(c, best) {
				best = c
			}
		}
		if best == i {
			return
		}
		q.h[i], q.h[best] = q.h[best], q.h[i]
		i = best
	}
}

func (q *heapQueue) Add(t Task) error {
	k := norm(t.Title)
	switch {
	case k == "" || q.seen[k]:
		return ErrDuplicate
	case len(q.h) >= capacity:
		return ErrFull
	}
	q.seen[k] = true
	q.seq++
	t.seq = q.seq
	q.h = append(q.h, t)
	q.up(len(q.h) - 1)
	return nil
}

func (q *heapQueue) Pop() (Task, bool) {
	if len(q.h) == 0 {
		return Task{}, false
	}
	top := q.h[0]
	q.h[0] = q.h[len(q.h)-1]
	q.h = q.h[:len(q.h)-1]
	q.down(0)
	return top, true
}

func (q *heapQueue) Pending() []Task { return append([]Task(nil), q.h...) }

// Reprioritise changes only priorities: the model cannot add or remove tasks
// this way. Then the heap is rebuilt bottom-up.
func (q *heapQueue) Reprioritise(p map[string]int) {
	for i := range q.h {
		if v, ok := p[norm(q.h[i].Title)]; ok {
			q.h[i].Priority = v
		}
	}
	for i := len(q.h)/2 - 1; i >= 0; i-- {
		q.down(i)
	}
}
