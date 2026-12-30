// Package demo is the narrated run.
package demo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	"prototypes/agent-patterns/evals/cost-latency-budgets/internal/domain"
	"prototypes/agent-patterns/evals/cost-latency-budgets/internal/repository"
	"prototypes/agent-patterns/evals/cost-latency-budgets/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// VirtualClock only moves when the fake model says time passed.
type VirtualClock struct {
	mu sync.Mutex
	t  time.Time
}

// Now reads the clock.
func (c *VirtualClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *VirtualClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// Script fakes three configurations. Answers are read from the prompt's own
// numbers; the delays and reply lengths are invented to make the point.
func Script(clock *VirtualClock) kit.Model {
	f := kit.NewFake()
	tasks := repository.Tasks()
	for i, task := range tasks {
		say := func(text string, d time.Duration) kit.Step {
			return func(req kit.Request) (*kit.Response, error) {
				clock.advance(d)
				return kit.Say(text)(req)
			}
		}
		f.On("lean", say(task.Want, 300*time.Millisecond))
		f.On("thorough", say(strings.Repeat("Let me verify each digit again. ", 40)+task.Want, 900*time.Millisecond))
		slow := 200 * time.Millisecond
		if i%10 == 9 { // one request in ten hits a slow tool retry
			slow = 6 * time.Second
		}
		f.On("retrying", say(task.Want, slow))
	}
	// A model that never stops calling a tool.
	f.On("runaway")
	for range 50 {
		f.On("runaway", kit.CallTools(kit.NewCall("search", map[string]any{"q": "again"})))
	}
	return f
}

var configs = []struct{ name, system string }{
	{"lean", "Reply with the number only."},
	{"thorough", "Explain and double-check at length, then give the number."},
	{"retrying", "Use tools if unsure, then give the number."},
}

// Run measures three configurations, then stops a runaway loop.
func Run(ctx context.Context, w io.Writer, m kit.Model, now func() time.Time) error {
	t := kit.NewTrace(w)
	price := domain.Price{Input: 8, Output: 40} // illustrative USD per million tokens
	limits := domain.Budget{MinAccuracy: 0.95, MaxP95: 2 * time.Second, MaxMeanCost: 0.002}
	store := &repository.Memory{}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 60})
	meter := service.Meter{Model: kit.Limit(m, budget), Now: now, Price: price, Store: store}
	t.Section("budget: accuracy >= %.0f%%, p95 <= %s, mean cost <= $%.4f", 100*limits.MinAccuracy, limits.MaxP95, limits.MaxMeanCost)
	for _, c := range configs {
		if err := meter.Run(ctx, c.name, c.system, repository.Tasks()); err != nil {
			return err
		}
		r := service.Judge(c.name, store.Of(c.name), limits)
		t.Log(c.name, "report", "accuracy=%.0f%% mean=%s p50=%s p95=%s cost/task=$%.5f violations=%v",
			100*r.Accuracy, r.Mean.Round(time.Millisecond), r.P50.Round(time.Millisecond), r.P95.Round(time.Millisecond), r.MeanCost, r.Violations)
	}
	t.Log("", "note", "an accuracy-only or mean-latency-only eval would miss what p95 and cost show")

	t.Section("runaway agent against a hard limit")
	search := kit.NewRegistry(kit.Tool{
		ToolDef: kit.ToolDef{Name: "search", Description: "search", Schema: kit.Object(map[string]kit.Schema{"q": kit.String("query")}, "q")},
		Run:     func(context.Context, json.RawMessage) (string, error) { return "no results", nil },
	})
	guard := kit.NewBudget(kit.Limits{MaxCalls: 4})
	model := kit.Traced(kit.Limit(m, guard), t)
	history := []kit.Message{kit.User("Find the answer.")}
	for { // bounded by guard: Complete fails once it is spent
		resp, err := model.Complete(ctx, kit.Request{Agent: "runaway", Messages: history, Tools: search.Defs()})
		if errors.Is(err, kit.ErrBudget) {
			t.Log("", "stopped", "%v", err)
			break
		}
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return err
		}
		if resp.StopReason != kit.StopToolUse {
			break
		}
		history = append(history, resp.Message, kit.Results(search.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	t.Log("", "budget", "eval run: %s; runaway: %s", budget, guard)
	return nil
}
