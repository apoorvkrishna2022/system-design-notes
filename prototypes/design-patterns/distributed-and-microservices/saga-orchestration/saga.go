package main

import (
	"errors"
	"fmt"
	"sync"
)

// Step is one local transaction and the action that semantically undoes it.
// Both must be idempotent: after a crash the orchestrator may repeat them.
type Step struct {
	Name       string
	Do         func(orderID string) error
	Compensate func(orderID string) error
}

type State struct {
	Done         int  // number of steps that committed
	Compensating bool // true once we have decided to roll back
	Finished     bool
	Failure      string // why we rolled back: a resumed saga must still report it
}

// SagaLog is the orchestrator's durable memory. In production: a table.
type SagaLog interface {
	Load(id string) State
	Save(id string, s State)
}

type MemLog struct {
	mu sync.Mutex
	m  map[string]State
}

func NewMemLog() *MemLog                  { return &MemLog{m: map[string]State{}} }
func (l *MemLog) Load(id string) State    { l.mu.Lock(); defer l.mu.Unlock(); return l.m[id] }
func (l *MemLog) Save(id string, s State) { l.mu.Lock(); defer l.mu.Unlock(); l.m[id] = s }

var ErrCrash = errors.New("orchestrator crashed")

// Orchestrator tells each service what to do, in order, and records progress.
type Orchestrator struct {
	Steps      []Step
	Log        SagaLog
	CrashAfter int // test hook: die after this many steps, 0 = never
}

// Run starts the saga or resumes it from the log.
func (o *Orchestrator) Run(id string) error {
	s := o.Log.Load(id)
	if s.Finished {
		return failure(s)
	}
	var cause error
	for !s.Compensating && s.Done < len(o.Steps) {
		if o.CrashAfter > 0 && s.Done == o.CrashAfter {
			return ErrCrash
		}
		step := o.Steps[s.Done]
		if err := step.Do(id); err != nil {
			cause = fmt.Errorf("%s: %w", step.Name, err)
			s.Compensating, s.Failure = true, cause.Error()
		} else {
			s.Done++
		}
		o.Log.Save(id, s)
	}
	if s.Compensating {
		// Undo committed steps in reverse order.
		for s.Done > 0 {
			step := o.Steps[s.Done-1]
			if err := step.Compensate(id); err != nil {
				return fmt.Errorf("compensate %s (will retry): %w", step.Name, err)
			}
			s.Done--
			o.Log.Save(id, s)
		}
	}
	s.Finished = true
	o.Log.Save(id, s)
	if cause != nil {
		return cause // this run saw the error itself, so keep it unwrappable
	}
	return failure(s)
}

// failure is nil for a saga that completed, and the logged reason otherwise.
func failure(s State) error {
	if s.Failure == "" {
		return nil
	}
	return errors.New(s.Failure)
}
