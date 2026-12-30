// Package demo narrates the scenarios and holds the fake model's scripts.
package demo

import (
	"context"
	"io"
	"strings"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/composed-workflow/internal/domain"
	"prototypes/agent-patterns/workflows/composed-workflow/internal/repository"
	"prototypes/agent-patterns/workflows/composed-workflow/internal/service"
)

// INVENTED replies, keyed by agent and change id, chosen to show how the
// comparison works. They are not evidence that pipelines beat single calls.
var replies = map[string]string{
	"single/docs": "none", "single/query": "sql-injection", "single/loop": "none",
	"triage/docs": "TRIVIAL", "triage/query": "CODE", "triage/loop": "CODE",
	"security/query": "sql-injection, hardcoded-secret", "logic/query": "ignored-error",
	"security/loop": "none", "logic/loop": "off-by-one, integer-overflow",
	"verifier/query": "sql-injection, ignored-error", "verifier/loop": "off-by-one",
}

func scripted() *kit.Fake {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		id, _, _ := strings.Cut(strings.TrimPrefix(req.Messages[0].Text, "change "), "\n")
		return kit.Say(replies[req.Agent+"/"+id])(req)
	})
}

// recorder keeps each call of one review, so that concurrent calls can be
// printed afterwards in a stable order.
type recorder struct {
	kit.Model
	mu    sync.Mutex
	lines map[string]string // agent -> reply
}

func (r *recorder) Complete(ctx context.Context, req kit.Request) (*kit.Response, error) {
	resp, err := r.Model.Complete(ctx, req)
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.lines[req.Agent] = "failed: " + err.Error()
	} else {
		r.lines[req.Agent] = resp.Message.Text
	}
	return resp, err
}

func (r *recorder) print(tr *kit.Trace) {
	for _, agent := range []string{"single", "triage", "security", "logic", "verifier"} {
		if line, ok := r.lines[agent]; ok {
			tr.Log(agent, "model", "%s", line)
		}
	}
	clear(r.lines)
}

// Run compares the two designs on the same labelled changes.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	changes := repository.Sample().All()
	designs := []struct {
		name  string
		build func(kit.Model) service.Reviewer
		limit int
	}{
		{"single call", service.Single, 3},
		{"route + parallel + verify", service.Pipeline, 12},
		{"failure: same pipeline, budget too small", service.Pipeline, 4},
	}
	for _, d := range designs {
		live, err := opts.Select(scripted())
		if err != nil {
			return err
		}
		tr.Section("%s", d.name)
		budget := kit.NewBudget(kit.Limits{MaxCalls: d.limit})
		rec := &recorder{Model: kit.Limit(live, budget), lines: map[string]string{}}
		review := d.build(rec)
		score, err := service.Evaluate(ctx, func(ctx context.Context, c domain.Change) ([]string, error) {
			tr.Log(c.ID, "diff", "%s", c.Diff)
			got, err := review(ctx, c)
			rec.print(tr)
			if err == nil {
				tr.Log(c.ID, "found", "%v (truth %v)", got, c.Bugs)
			}
			return got, err
		}, changes)
		if err != nil {
			tr.Log("", "stopped", "%v; a partial score would mislead, so none is shown", err)
		} else {
			tr.Log("", "score", "found=%d missed=%d false alarms=%d", score.Found, score.Missed, score.False)
		}
		tr.Log("", "cost", "%s", budget)
	}
	return nil
}
