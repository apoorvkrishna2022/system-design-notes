// Package service implements shadow traffic, canary stages and gates.
package service

import (
	"context"
	"fmt"
	"strings"

	"prototypes/agent-patterns/evals/shadow-canary/internal/domain"
	"prototypes/agent-patterns/evals/shadow-canary/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Version is one released configuration: prompt (and in real life model).
type Version struct{ Name, Prompt string }

// Release holds what the rollout needs.
type Release struct {
	Model           kit.Model
	Outbox          repository.Outbox
	Base, Candidate Version
}

// Serve answers a request. A reply starting with "EMAIL" triggers a side effect
// unless dryRun is set: shadow traffic must never act on the world.
func (r *Release) Serve(ctx context.Context, v Version, q domain.Request, dryRun bool) (domain.Outcome, error) {
	out, err := kit.Ask(ctx, r.Model, v.Name, v.Prompt, q.Text)
	if err != nil {
		return domain.Outcome{}, err
	}
	kind, body, ok := strings.Cut(out, ":")
	o := domain.Outcome{Valid: ok && (kind == "EMAIL" || kind == "REPLY")}
	if kind == "EMAIL" && !dryRun {
		r.Outbox.Send(q.User)
	}
	// Stand-in for user behaviour: a curt answer to an angry user escalates.
	o.Escalated = !dryRun && strings.Contains(q.Text, "angry") && !strings.Contains(body, "sorry")
	return o, nil
}

// Shadow runs the candidate on mirrored requests. Its replies are discarded.
func (r *Release) Shadow(ctx context.Context, qs []domain.Request) (domain.Metrics, error) {
	var m domain.Metrics
	for _, q := range qs {
		o, err := r.Serve(ctx, r.Candidate, q, true)
		if err != nil {
			return m, err
		}
		m.Add(o)
	}
	return m, nil
}

// Stage serves percent of users with the candidate and the rest with the base.
func (r *Release) Stage(ctx context.Context, percent int, qs []domain.Request) (base, cand domain.Metrics, err error) {
	for _, q := range qs {
		v, m := r.Base, &base
		if Bucket(r.Candidate.Name, q.User) < percent {
			v, m = r.Candidate, &cand
		}
		o, err := r.Serve(ctx, v, q, false)
		if err != nil {
			return base, cand, err
		}
		m.Add(o)
	}
	return base, cand, nil
}

// Decision is the gate's answer.
type Decision string

// The three answers. Hold means: not enough evidence either way.
const (
	Advance  Decision = "advance"
	Hold     Decision = "hold"
	Rollback Decision = "rollback"
)

// Gate compares the candidate with the base. Invalid output is rolled back on
// an absolute limit; behaviour metrics need a minimum sample and a z-score.
func Gate(base, cand domain.Metrics, minN int) (Decision, string) {
	if cand.N > 0 && cand.Invalid*10 > cand.N {
		return Rollback, fmt.Sprintf("invalid output %d/%d is over 10%%", cand.Invalid, cand.N)
	}
	if cand.N < minN {
		return Hold, fmt.Sprintf("only %d candidate requests, need %d", cand.N, minN)
	}
	if z := ZScore(base.Escalated, base.N, cand.Escalated, cand.N); z > 2.33 {
		return Rollback, fmt.Sprintf("escalations %d/%d vs %d/%d, z=%.1f", cand.Escalated, cand.N, base.Escalated, base.N, z)
	}
	return Advance, "gates passed"
}
