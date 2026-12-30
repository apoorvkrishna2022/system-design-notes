// Package demo compares one greedy trajectory with tree search.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/lats/internal/domain"
	"prototypes/agent-patterns/reasoning/lats/internal/repository"
	"prototypes/agent-patterns/reasoning/lats/internal/service"
)

// Task is the shopping goal.
var Task = domain.Task{Text: "Buy a blue mug costing at most 15.", Kind: "mug", Colour: "blue", MaxPrice: 15}

// Script answers by the action history found in the prompt.
func Script() *kit.Fake {
	acts := map[string]string{
		"":           "search mug\nsearch cup",
		"search mug": "buy m1\nbuy m2",
		"search cup": "buy c7\nbuy zz",
	}
	ratings := map[string]string{"search mug": "0.8", "search cup": "0.4"}
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		_, rest, _ := strings.Cut(req.Messages[0].Text, "Actions so far: ")
		history, _, _ := strings.Cut(rest, "\n")
		text := "The first blue mug found was too expensive; try other search words."
		switch req.Agent {
		case "act":
			text = acts[history]
		case "value":
			text = ratings[history]
		}
		return kit.Say(text)(req)
	})
}

// Env builds the environment.
func Env() service.Env { return service.Env{Catalogue: repository.Default(), Task: Task} }

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	for _, sc := range []struct {
		title      string
		iterations int
	}{
		{"1. failure: a single trajectory, no second chance", 1},
		{"2. tree search: back up the reward, reflect, explore elsewhere", 6},
	} {
		live, err := opts.Select(Script())
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 30})
		search := service.New(kit.Limit(live, budget), Env(), repository.NewTree(), tr)
		search.Iterations = sc.iterations
		tr.Section("%s", sc.title)
		node, err := search.Run(ctx)
		if err != nil {
			fmt.Fprintf(w, "stopped: %v (best reward %.2f)\n", err, node.Reward)
		} else {
			fmt.Fprintf(w, "solved: %s (reward %.2f)\n", strings.Join(node.Actions, " | "), node.Reward)
		}
		fmt.Fprintln(w, "cost:", budget)
	}
	return nil
}
