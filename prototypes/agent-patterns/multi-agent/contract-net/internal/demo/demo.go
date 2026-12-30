// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/contract-net/internal/domain"
	"prototypes/agent-patterns/multi-agent/contract-net/internal/repository"
	"prototypes/agent-patterns/multi-agent/contract-net/internal/service"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func bid(cost int, conf float64) kit.Step {
	return kit.Say(fmt.Sprintf(`{"accept":true,"cost":%d,"confidence":%g}`, cost, conf))
}

func script() *kit.Fake {
	return kit.NewFake().
		On("sprinter", bid(5, 0.99), kit.Say("a: 1, b: 2"), bid(5, 0.99)). // cheap, overconfident, wrong
		On("careful", bid(8, 0.9), kit.Say(`{"a":1,"b":2}`), bid(8, 0.9), kit.Say(`{"x":7}`)).
		On("poet", kit.Say("I would love to!"), kit.Say(`{"accept":false,"cost":1,"confidence":0}`))
}

func wantJSON(keys ...string) func(string) error {
	return func(s string) error {
		var m map[string]int
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			return errors.New("result is not a JSON object of integers")
		}
		for _, k := range keys {
			if _, ok := m[k]; !ok {
				return fmt.Errorf("missing key %q", k)
			}
		}
		return nil
	}
}

// Run announces two tasks.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 14})
	dir := repository.NewMemory(
		domain.Contractor{Name: "sprinter", System: "You are fast and cheap."},
		domain.Contractor{Name: "careful", System: "You are thorough."},
		domain.Contractor{Name: "poet", System: "You write verse."})
	// Bids are concurrent, so the manager logs them after all have arrived.
	mgr := service.Manager{Model: kit.Limit(live, budget), Directory: dir, Trace: trace}
	for _, t := range []domain.Task{
		{ID: "task-1", Description: "Convert 'a=1, b=2' to a JSON object.", Check: wantJSON("a", "b")},
		{ID: "task-2", Description: "Convert 'x=7' to a JSON object.", Check: wantJSON("x")},
	} {
		trace.Section("%s: %s", t.ID, t.Description)
		out, who, err := mgr.Award(ctx, t)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s delivered %s\n", who, out)
	}
	trace.Section("track records after both tasks")
	for _, c := range dir.All() {
		trace.Log(c.Name, "record", "won %d, passed %d, reliability %.2f", c.Won, c.Passed, c.Reliability())
	}
	fmt.Fprintf(w, "spend: %s\n", budget)
	return nil
}
