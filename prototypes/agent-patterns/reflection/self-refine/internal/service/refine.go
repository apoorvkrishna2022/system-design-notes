// Package service implements Self-Refine: one model produces, scores its own
// output on several criteria, and refines it using the whole score history.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/internal/shared"
	"prototypes/agent-patterns/reflection/self-refine/internal/repository"
)

// Criteria are scored 1..5 each.
var Criteria = []string{"clarity", "specificity", "brevity"}

const system = "You write and improve short texts. Follow the requested reply format exactly."

type feedback struct {
	Scores map[string]int `json:"scores"`
	Advice string         `json:"advice"`
}

type Refiner struct {
	Model    kit.Model
	Drafts   repository.Drafts
	Target   int // stop once the total reaches this
	MaxIter  int // drafts, including the first
	Patience int // stop after this many drafts in a row without a new best
}

var ErrNoScoredDraft = errors.New("no draft received usable feedback")

// Run returns the best draft seen, which need not be the last one.
func (r Refiner) Run(ctx context.Context, task string) (repository.Draft, string, error) {
	text, err := kit.Ask(ctx, r.Model, "generate", system, task)
	if err != nil {
		return repository.Draft{}, "", err
	}
	stale, stop := 0, "iteration limit"
	for i := 1; i <= r.MaxIter; i++ {
		d, err := r.score(ctx, task, text, i)
		if err != nil {
			return repository.Draft{}, "", err
		}
		best, had := r.Drafts.Best()
		r.Drafts.Add(d)
		if d.Scores != nil && (!had || d.Total > best.Total) {
			stale = 0
		} else {
			stale++
		}
		if d.Scores != nil && d.Total >= r.Target {
			stop = "target score reached"
			break
		}
		if stale >= r.Patience {
			stop = "no improvement"
			break
		}
		if i == r.MaxIter {
			break
		}
		if text, err = kit.Ask(ctx, r.Model, "refine", system, r.refinePrompt(task)); err != nil {
			return repository.Draft{}, "", err
		}
	}
	best, ok := r.Drafts.Best()
	if !ok {
		return repository.Draft{}, stop, ErrNoScoredDraft
	}
	return best, stop, nil
}

func (r Refiner) score(ctx context.Context, task, text string, i int) (repository.Draft, error) {
	d := repository.Draft{Iteration: i, Text: text}
	reply, err := kit.Ask(ctx, r.Model, "feedback", system, fmt.Sprintf(
		"Task: %s\nDraft:\n%s\nScore %s from 1 to 5. Reply only with JSON: {\"scores\": {...}, \"advice\": \"...\"}",
		task, text, strings.Join(Criteria, ", ")))
	if err != nil {
		return d, err
	}
	var f feedback
	if shared.ParseJSON(reply, &f) != nil || len(f.Scores) != len(Criteria) {
		return d, nil // unusable: the draft stays unscored
	}
	total := 0
	for _, c := range Criteria {
		s, ok := f.Scores[c]
		if !ok || s < 1 || s > 5 {
			return d, nil // a score of 999 must not win
		}
		total += s // added here, never taken from the model
	}
	d.Scores, d.Total, d.Advice = f.Scores, total, f.Advice
	return d, nil
}

func (r Refiner) refinePrompt(task string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Task: %s\nEarlier drafts, oldest first:\n", task)
	for _, d := range r.Drafts.All() {
		fmt.Fprintf(&b, "%d. %q total=%d advice=%q\n", d.Iteration, d.Text, d.Total, d.Advice)
	}
	b.WriteString("Write a better draft. Reply with the text only.")
	return b.String()
}
