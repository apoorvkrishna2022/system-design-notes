// Package demo narrates the scenarios and holds the fake model's scripts.
package demo

import (
	"context"
	"errors"
	"io"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/parallel-sectioning/internal/service"
)

const diff = `+ rows := db.Query("SELECT * FROM users WHERE name='" + name + "'")
+ for _, u := range users { fetchOrders(u.ID) }`

// delayed adds a fixed network delay to the fake, so that the timing difference
// between sequential and parallel is real and measurable.
type delayed struct {
	kit.Model
	d time.Duration
}

func (m delayed) Complete(ctx context.Context, req kit.Request) (*kit.Response, error) {
	select {
	case <-time.After(m.d):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return m.Model.Complete(ctx, req)
}

func script(errorsStep kit.Step) *kit.Fake {
	return kit.NewFake().
		On("security", kit.Say("ISSUE: SQL built by string concatenation (injection)")).
		On("performance", kit.Say("ISSUE: one query per user inside a loop")).
		On("errors", errorsStep)
}

// Run plays the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	ok := kit.Say("ISSUE: error from db.Query is ignored")
	tr.Section("Each reviewer gets the same diff and its own narrow prompt")
	tr.Log("", "diff", "%s", diff)
	for _, s := range service.Sections {
		tr.Log(s.Name, "prompt", "%s", s.System)
	}
	scenarios := []struct {
		title string
		limit int
		step  kit.Step
	}{
		{"One call at a time", 1, ok},
		{"All three at once", 3, ok},
		{"Failure: one reviewer errors; the report must not say APPROVED", 3, kit.Fail(errors.New("503 overloaded"))},
	}
	for _, s := range scenarios {
		live, err := opts.Select(script(s.step))
		if err != nil {
			return err
		}
		if !opts.Live {
			live = delayed{live, 100 * time.Millisecond}
		}
		tr.Section("%s", s.title)
		budget := kit.NewBudget(kit.Limits{MaxCalls: len(service.Sections)})
		start := time.Now()
		report := service.Review(ctx, kit.Limit(live, budget), diff, s.limit)
		elapsed := time.Since(start).Round(10 * time.Millisecond)
		// Printed after the join, so the order is stable.
		for _, f := range report.Findings {
			if f.Err != nil {
				tr.Log(f.Section, "failed", "%v", f.Err)
				continue
			}
			for _, i := range f.Issues {
				tr.Log(f.Section, "issue", "%s", i)
			}
		}
		tr.Log("", "verdict", "%s (limit %d, took %v; %s)", report.Verdict(), s.limit, elapsed, budget)
	}
	return nil
}
