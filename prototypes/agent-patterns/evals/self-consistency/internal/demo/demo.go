// Package demo is the narrated run.
package demo

import (
	"context"
	"io"

	"prototypes/agent-patterns/evals/self-consistency/internal/repository"
	"prototypes/agent-patterns/evals/self-consistency/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const samples = 5

// Script is the fake model. Its sampled replies are written to show four
// cases: a first sample that is wrong, clean agreement, scattered answers and
// confident agreement on a wrong answer.
func Script() kit.Model {
	f := kit.NewFake()
	for id, answers := range map[string][]string{
		"basket":  {"84", "69", "69", "69", "99"},
		"trip":    {"150", "150", "150", "150", "150"},
		"founded": {"1642", "1710", "1588", "1642", "1803"},
		"trick":   {"10", "10", "10", "10", "5"},
	} {
		for _, a := range answers {
			f.On(id, kit.Say("Working it through. Answer: "+a))
		}
	}
	return f
}

// Run samples each question and compares one sample with the vote.
func Run(ctx context.Context, w io.Writer, m kit.Model) error {
	t := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 25})
	model := kit.Limit(m, budget)
	for _, q := range repository.Default().All() {
		t.Section("%s: %s", q.ID, q.Prompt)
		replies, err := service.Sample(ctx, model, q, samples)
		if err != nil {
			return err
		}
		for _, r := range replies {
			t.Log("", "sample", "%s", r)
		}
		vote := service.Tally(replies)
		first, _ := service.Extract(replies[0])
		t.Log("", "vote", "counts=%v majority=%q agreement=%.0f%%", vote.Counts, vote.Answer, 100*vote.Agreement)
		answer, ok := service.Accept(vote, 0.6)
		switch {
		case !ok:
			t.Log("", "result", "flagged as unreliable: samples disagree, send to a human or retrieval")
		case q.Truth == "":
			t.Log("", "result", "accepted %q, but code cannot verify it", answer)
		default:
			t.Log("", "result", "truth=%s first-sample correct=%t majority correct=%t", q.Truth, first == q.Truth, answer == q.Truth)
		}
	}
	t.Log("", "note", "agreement measures stability, not correctness")
	t.Log("", "budget", "%s", budget)
	return nil
}
