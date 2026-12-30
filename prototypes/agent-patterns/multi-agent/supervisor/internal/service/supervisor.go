// Package service is the control flow: one router, many workers, hub and spoke.
package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/supervisor/internal/domain"
	"prototypes/agent-patterns/multi-agent/supervisor/internal/repository"
)

var decisionSchema = kit.Object(map[string]kit.Schema{
	"next": kit.String("worker name or FINISH"), "task": kit.String("self-contained task"),
	"answer": kit.String("final answer when next is FINISH"),
}, "next")

// Supervisor routes work. Workers never talk to each other or see each other's
// transcripts: everything passes through the ledger.
type Supervisor struct {
	Model     kit.Model
	Workers   map[string]agent.Agent
	Ledger    repository.Ledger
	MaxRounds int
}

// Run loops: ask the router, run the chosen worker, record the result.
func (s Supervisor) Run(ctx context.Context, goal string) (string, error) {
	rounds := s.MaxRounds
	if rounds <= 0 {
		rounds = 8
	}
	names := slices.Sorted(maps.Keys(s.Workers))
	system := "You supervise these workers: " + strings.Join(names, ", ") +
		`. Reply with JSON only: {"next":"<worker>","task":"..."} or {"next":"FINISH","answer":"..."}.`
	rejected := 0
	for range rounds {
		text, err := agent.Run(ctx, s.Model, agent.Agent{Name: "supervisor", System: system}, s.brief(goal))
		if err != nil {
			return "", err
		}
		d, err := agent.Decode[domain.Decision](text, decisionSchema)
		if err == nil && d.Next == domain.Finish {
			return d.Answer, nil
		}
		if err == nil {
			err = s.validate(d)
		}
		if err != nil {
			// Feed the mistake back instead of crashing, but only so many times.
			s.Ledger.Append(domain.Entry{Worker: d.Next, Task: d.Task, Output: "rejected: " + err.Error(), Failed: true})
			if rejected++; rejected >= 3 {
				return "", fmt.Errorf("%w: %v", domain.ErrStuck, err)
			}
			continue
		}
		out, err := agent.Run(ctx, s.Model, s.Workers[d.Next], d.Task)
		if errors.Is(err, kit.ErrBudget) || ctx.Err() != nil {
			return "", err
		}
		entry := domain.Entry{Worker: d.Next, Task: d.Task, Output: out}
		if err != nil {
			entry.Output, entry.Failed = err.Error(), true
		}
		s.Ledger.Append(entry)
	}
	return "", fmt.Errorf("%w: no FINISH after %d rounds", domain.ErrStuck, rounds)
}

func (s Supervisor) validate(d domain.Decision) error {
	if _, ok := s.Workers[d.Next]; !ok {
		return fmt.Errorf("no worker named %q", d.Next)
	}
	for _, e := range s.Ledger.Entries() {
		if !e.Failed && e.Worker == d.Next && e.Task == d.Task {
			return errors.New("that exact task is already done, read the ledger")
		}
	}
	return nil
}

func (s Supervisor) brief(goal string) string {
	var b strings.Builder
	b.WriteString("Goal: " + goal + "\nLedger:")
	for _, e := range s.Ledger.Entries() {
		fmt.Fprintf(&b, "\n- %s(%q) -> %s", e.Worker, e.Task, e.Output)
	}
	return b.String()
}
