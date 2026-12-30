// Package repository stores tasks and trial results.
package repository

import (
	"slices"
	"strconv"
	"sync"

	"prototypes/agent-patterns/evals/repeated-trials/internal/domain"
)

// Results records trial outcomes. In production this is the eval run store.
type Results interface {
	Record(agent, taskID string, ok bool)
	Of(agent string) []domain.Trials // one entry per task, in first-seen order
}

// Memory is a concurrency-safe Results, so trials could run in parallel.
type Memory struct {
	mu   sync.Mutex
	rows []domain.Trials
}

// Record adds one trial.
func (m *Memory) Record(agent, taskID string, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := slices.IndexFunc(m.rows, func(r domain.Trials) bool { return r.Agent == agent && r.TaskID == taskID })
	if i < 0 {
		m.rows = append(m.rows, domain.Trials{Agent: agent, TaskID: taskID})
		i = len(m.rows) - 1
	}
	m.rows[i].N++
	if ok {
		m.rows[i].Successes++
	}
}

// Of returns one agent's rows.
func (m *Memory) Of(agent string) []domain.Trials {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Trials
	for _, r := range m.rows {
		if r.Agent == agent {
			out = append(out, r)
		}
	}
	return out
}

// Tasks returns arithmetic tasks with computed answers.
func Tasks() []domain.Task {
	var out []domain.Task
	for i, p := range [][2]int{{17, 23}, {48, 52}, {31, 29}, {64, 16}, {99, 7}} {
		out = append(out, domain.Task{
			ID:     "t" + strconv.Itoa(i+1),
			Prompt: "What is " + strconv.Itoa(p[0]) + " times " + strconv.Itoa(p[1]) + "? Reply with the number only.",
			Want:   strconv.Itoa(p[0] * p[1]),
		})
	}
	return out
}
