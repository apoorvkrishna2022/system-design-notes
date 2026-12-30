// Package demo is the narrated run.
package demo

import (
	"context"
	"io"

	"prototypes/agent-patterns/evals/repeated-trials/internal/repository"
	"prototypes/agent-patterns/evals/repeated-trials/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const (
	trials = 20
	k      = 3
)

var agents = []struct{ name, system string }{
	{"fast", "Answer immediately."},
	{"careful", "Check your multiplication before answering."},
}

// Script is the fake model. Which trials fail is fixed by these strings
// (x = wrong reply), one per task: "fast" is flaky, "careful" is steadier but
// never gets the last task.
func Script() kit.Model {
	patterns := map[string][]string{
		"fast":    {"..x...x..x....x..x..", ".x....x...x...x....x", "...x..x.....x..x.x..", "..x....x...x.....x..", ".x...x..x..x...x..x."},
		"careful": {"....................", "....................", "....................", ".........x..........", "xxxxxxxxxxxxxxxxxxxx"},
	}
	f := kit.NewFake()
	tasks := repository.Tasks()
	for agent, rows := range patterns {
		for i, row := range rows {
			for _, c := range row {
				answer := tasks[i].Want
				if c == 'x' {
					answer += "1"
				}
				f.On(agent+"/"+tasks[i].ID, kit.Say(answer))
			}
		}
	}
	return f
}

// Run shows a single-trial leaderboard, then the repeated one.
func Run(ctx context.Context, w io.Writer, m kit.Model) error {
	t := kit.NewTrace(w)
	tasks := repository.Tasks()
	res := &repository.Memory{}
	budget := kit.NewBudget(kit.Limits{MaxCalls: len(agents) * len(tasks) * trials})
	model := kit.Limit(m, budget)
	for _, a := range agents {
		if err := service.Run(ctx, model, res, a.name, a.system, tasks, trials); err != nil {
			return err
		}
	}
	t.Section("per task, %d trials each", trials)
	for _, a := range agents {
		for _, r := range res.Of(a.name) {
			ci := service.Wilson(r.Successes, r.N)
			t.Log(a.name, "task", "%s %2d/%d  95%% CI [%.2f, %.2f]  pass@%d=%.3f pass^%d=%.3f", r.TaskID, r.Successes, r.N, ci.Low, ci.High,
				k, service.PassAt(r.Successes, r.N, k), k, service.PassPow(r.Successes, r.N, k))
		}
	}
	t.Section("agent summaries")
	for _, a := range agents {
		s := service.Summarize(a.name, res.Of(a.name), k)
		t.Log(a.name, "total", "success %.0f%% CI [%.2f, %.2f]  pass@%d=%.3f  pass^%d=%.3f", 100*s.Rate, s.CI.Low, s.CI.High, k, s.PassAt, k, s.PassPow)
	}
	a, b := service.Summarize(agents[0].name, res.Of(agents[0].name), k), service.Summarize(agents[1].name, res.Of(agents[1].name), k)
	best := func(x, y float64) string {
		switch {
		case x > y:
			return a.Agent
		case y > x:
			return b.Agent
		}
		return "tie"
	}
	t.Log("", "winner", "by success rate: %s; by pass@%d: %s; by pass^%d: %s", best(a.Rate, b.Rate), k, best(a.PassAt, b.PassAt), k, best(a.PassPow, b.PassPow))
	t.Log("", "overlap", "success-rate intervals overlap: %t", a.CI.Low <= b.CI.High && b.CI.Low <= a.CI.High)
	t.Section("why one run misleads")
	five := service.Wilson(5, 5)
	t.Log("", "naive", "5 of 5 looks like 100%%, but the 95%% interval is [%.2f, %.2f]", five.Low, five.High)
	t.Log("", "note", "pass@k suits 'a user can retry'; pass^k suits 'it must work every time'")
	t.Log("", "budget", "%s", budget)
	return nil
}
