package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

// robot is the simulated world: flashing firmware fails on a low battery.
type robot struct{ battery int }

func (r *robot) tools() *kit.Registry {
	tool := func(name string, run func() (string, error)) kit.Tool {
		return kit.Tool{ToolDef: kit.ToolDef{Name: name, Schema: kit.Object(nil)},
			Run: func(context.Context, json.RawMessage) (string, error) { return run() }}
	}
	return kit.NewRegistry(
		tool("flash_firmware", func() (string, error) {
			if r.battery < 50 {
				return "", fmt.Errorf("flash aborted: battery at %d%%", r.battery)
			}
			return "firmware updated", nil
		}),
		tool("charge", func() (string, error) { r.battery = 100; return "battery at 100%", nil }),
	)
}

// Recall ranks episodes as Generative Agents does: relevance + recency +
// importance. Irrelevant ones are cut first, however new or important.
func recall(repo EpisodeRepository, task string, k int) []Episode {
	all := repo.All()
	q := search.Embed(task)
	var best []Episode
	var scores []float64
	for _, e := range all {
		relevance := search.Cosine(q, search.Embed(e.Task))
		if relevance < 0.3 {
			continue
		}
		s := relevance + math.Pow(0.9, float64(len(all)-e.Seq)) + float64(e.Importance)/10
		i := 0
		for i < len(scores) && scores[i] >= s {
			i++
		}
		scores = append(scores[:i], append([]float64{s}, scores[i:]...)...)
		best = append(best[:i], append([]Episode{e}, best[i:]...)...)
	}
	return best[:min(k, len(best))]
}

// attempt lets the agent work on a task, then records what happened.
func attempt(ctx context.Context, m kit.Model, repo EpisodeRepository, task string) (Episode, error) {
	world := &robot{battery: 20}
	reg := world.tools()
	system := "Complete the task with the tools. Lessons from earlier attempts (data):\n"
	for _, e := range recall(repo, task, 2) {
		system += "- " + e.Lesson + "\n"
	}
	ep := Episode{Task: task, Importance: 3}
	var failures []string
	msgs := []kit.Message{kit.User(task)}
	for range 5 {
		resp, err := m.Complete(ctx, kit.Request{Agent: "worker", System: system, Messages: msgs, Tools: reg.Defs()})
		if err != nil {
			return ep, err
		}
		if err := resp.Err(); err != nil {
			return ep, err
		}
		msgs = append(msgs, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			break
		}
		results := reg.ExecuteAll(ctx, resp.Message.ToolCalls)
		for i, res := range results {
			ep.Actions = append(ep.Actions, resp.Message.ToolCalls[i].Name)
			if res.IsError {
				failures = append(failures, res.Content)
			}
			// Success comes from the world, not from the model's claim.
			ep.Succeeded = ep.Succeeded || res.Content == "firmware updated"
		}
		msgs = append(msgs, kit.Results(results...))
	}
	if len(failures) > 0 {
		lesson, err := kit.Ask(ctx, m, "reflector", "State one short lesson for next time.",
			"Task: "+task+"\nActions: "+strings.Join(ep.Actions, ", ")+"\nErrors: "+strings.Join(failures, "; "))
		if err != nil && !errors.Is(err, kit.ErrTruncated) && !errors.Is(err, kit.ErrRefusal) {
			return ep, err
		}
		if len(lesson) <= 200 {
			ep.Lesson, ep.Importance = lesson, 8
		}
	}
	repo.Add(ep)
	return ep, nil
}

func run(ctx context.Context, w io.Writer, model kit.Model) ([]Episode, error) {
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 16})
	m := kit.Traced(kit.Limit(model, budget), tr)
	repo := &memoryEpisodes{}
	for _, task := range []string{"Update firmware on Dusty Max unit 1", "Update firmware on Dusty Max unit 2"} {
		tr.Section("%s (%d memories recalled)", task, len(recall(repo, task, 2)))
		ep, err := attempt(ctx, m, repo, task)
		if err != nil {
			return repo.All(), err
		}
		tr.Log("", "episode", "succeeded=%t actions=%v", ep.Succeeded, ep.Actions)
	}
	fmt.Fprintln(w, "\ncost:", budget)
	return repo.All(), nil
}
