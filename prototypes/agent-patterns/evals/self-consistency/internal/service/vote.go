// Package service samples a model repeatedly and votes on the answers.
package service

import (
	"context"
	"fmt"
	"strings"

	"prototypes/agent-patterns/evals/self-consistency/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Extract takes the text after the last "Answer:". Reasoning paths differ in
// wording, so votes must be on the final answer, not the whole reply.
func Extract(reply string) (string, bool) {
	i := strings.LastIndex(reply, "Answer:")
	if i < 0 {
		return "", false
	}
	a := strings.ToLower(strings.Trim(strings.TrimSpace(reply[i+len("Answer:"):]), ".$"))
	return a, a != ""
}

// Tally counts answers. A reply with no answer still counts as a sample, so it
// lowers agreement. A tie gives no winner.
func Tally(replies []string) domain.Vote {
	v := domain.Vote{Counts: map[string]int{}, Samples: len(replies)}
	best, tied := 0, false
	for _, r := range replies {
		a, ok := Extract(r)
		if !ok {
			continue
		}
		v.Counts[a]++
		switch n := v.Counts[a]; {
		case n > best:
			best, v.Answer, tied = n, a, false
		case n == best:
			tied = true
		}
	}
	if tied {
		v.Answer, best = "", 0
	}
	if v.Samples > 0 {
		v.Agreement = float64(best) / float64(v.Samples)
	}
	return v
}

// Sample makes k independent calls. Self-consistency costs k times as much.
func Sample(ctx context.Context, m kit.Model, q domain.Question, k int) ([]string, error) {
	var out []string
	for i := range k {
		reply, err := kit.Ask(ctx, m, q.ID, "Think step by step. End with 'Answer: <value>'.", q.Prompt)
		if err != nil {
			return out, fmt.Errorf("%s sample %d: %w", q.ID, i+1, err)
		}
		out = append(out, reply)
	}
	return out, nil
}

// Accept returns the voted answer only when enough samples agree.
func Accept(v domain.Vote, threshold float64) (string, bool) {
	if v.Answer == "" || v.Agreement < threshold {
		return "", false
	}
	return v.Answer, true
}
