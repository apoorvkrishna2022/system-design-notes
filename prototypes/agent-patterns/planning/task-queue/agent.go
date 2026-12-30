// Task-queue agent (BabyAGI style): pop the most important task, execute it,
// let a creation agent add follow-ups, let a prioritisation agent reorder.
package main

import (
	"context"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

var tasksSchema = kit.Object(map[string]kit.Schema{
	"tasks": kit.Array("tasks", kit.Object(map[string]kit.Schema{
		"title": kit.String("task"), "priority": kit.Integer("higher runs first"),
	}, "title", "priority")),
}, "tasks")

const maxRounds = 6

type Agent struct {
	Model kit.Model
	Queue TaskRepository
	Trace *kit.Trace
}

func (a *Agent) tasks(ctx context.Context, agent, prompt string) ([]Task, error) {
	text, err := kit.Ask(ctx, a.Model, agent, `Reply JSON only: {"tasks":[{"title":"...","priority":1}]}. An empty list is fine.`, prompt)
	if err != nil {
		return nil, err
	}
	var in struct{ Tasks []Task }
	return in.Tasks, planio.Decode(text, tasksSchema, &in)
}

// Run returns the results in execution order. Without a round limit this
// pattern has no natural end: each result can always suggest more work.
func (a *Agent) Run(ctx context.Context, objective string) (results []string, err error) {
	if err := a.Queue.Add(Task{Title: "plan how to: " + objective, Priority: 1}); err != nil {
		return nil, err
	}
	for round := 1; round <= maxRounds; round++ {
		t, ok := a.Queue.Pop()
		if !ok {
			return results, nil
		}
		a.Trace.Section("round %d: %s", round, t.Title)
		out, err := kit.Ask(ctx, a.Model, "executor", "Do the task and report briefly.", "Objective: "+objective+"\nTask: "+t.Title)
		if err != nil {
			return results, err
		}
		results = append(results, t.Title+" -> "+out)
		created, err := a.tasks(ctx, "creator", "Objective: "+objective+"\nLast result: "+out+"\nAdd new tasks only if needed.")
		if err != nil {
			return results, err
		}
		for _, c := range created {
			if err := a.Queue.Add(c); err != nil {
				a.Trace.Log("", "drop", "%s: %v", c.Title, err)
			}
		}
		if pending := a.Queue.Pending(); len(pending) > 1 {
			var list []string
			for _, p := range pending {
				list = append(list, p.Title)
			}
			ranked, err := a.tasks(ctx, "prioritiser", "Objective: "+objective+"\nRe-rank: "+strings.Join(list, "; "))
			if err != nil {
				return results, err
			}
			p := map[string]int{}
			for _, r := range ranked {
				p[norm(r.Title)] = r.Priority
			}
			a.Queue.Reprioritise(p)
		}
	}
	if n := len(a.Queue.Pending()); n > 0 {
		return results, fmt.Errorf("round limit %d reached with %d tasks still queued", maxRounds, n)
	}
	return results, nil
}
