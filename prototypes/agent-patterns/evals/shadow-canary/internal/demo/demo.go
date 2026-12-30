// Package demo narrates two releases.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/shadow-canary/internal/repository"
	"prototypes/agent-patterns/evals/shadow-canary/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Scripted behaves according to the prompt: the "short" prompt drops apologies.
func Scripted() kit.Model {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		angry := strings.Contains(req.Messages[0].Text, "angry")
		switch {
		case angry && strings.Contains(req.System, "short"):
			return kit.Say("EMAIL: ticket opened.")(req)
		case angry:
			return kit.Say("EMAIL: sorry about this, I opened a ticket.")(req)
		}
		return kit.Say("REPLY: your order is on the way.")(req)
	})
}

const format = "Answer as REPLY:<text> or, for complaints, EMAIL:<text> which emails the user. "

// Store is what the demo needs from a repository.
type Store interface {
	repository.Traffic
	repository.Outbox
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, store Store) error {
	live, err := opts.Select(Scripted())
	if err != nil {
		return err
	}
	limit, stages, size, few := 2500, []int{5, 25, 100}, 700, 200
	if opts.Live { // keep a paid run small
		limit, stages, size, few = 100, []int{50}, 40, 10
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: limit, MaxTokens: 500_000})
	r := &service.Release{Model: sample(kit.Limit(live, budget), w, 2), Outbox: store,
		Base:      service.Version{Name: "v1", Prompt: format + "Be warm."},
		Candidate: service.Version{Name: "v2", Prompt: format + "Be short."}}
	fmt.Fprintln(w, opts.Banner())

	shadowN := min(size, 140)
	m, err := r.Shadow(ctx, store.Take(0, shadowN))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nSHADOW %d mirrored requests: invalid=%d, emails really sent=%d (dry run)\n  offline view: fine. User reactions cannot be seen, nobody saw the replies.\n", m.N, m.Invalid, store.Count())

	from := shadowN
	for _, p := range stages {
		base, cand, err := r.Stage(ctx, p, store.Take(from, size))
		if err != nil {
			return err
		}
		from += size
		d, why := service.Gate(base, cand, 100)
		fmt.Fprintf(w, "CANARY %3d%%: base n=%d esc=%d | candidate n=%d esc=%d -> %s (%s)\n", p, base.N, base.Escalated, cand.N, cand.Escalated, d, why)
		if d == service.Rollback {
			fmt.Fprintln(w, "  all users are back on v1; the other 75%+ never saw v2")
			break
		}
	}
	base, cand, err := r.Stage(ctx, 5, store.Take(1, few))
	if err != nil {
		return err
	}
	naive, _ := service.Gate(base, cand, 0)
	safe, why := service.Gate(base, cand, 100)
	fmt.Fprintf(w, "\nfailure case, judging on a handful of requests (candidate n=%d): naive gate says %s, gate with a minimum sample says %s (%s)\n%s\n",
		cand.N, naive, safe, why, budget)
	return nil
}
