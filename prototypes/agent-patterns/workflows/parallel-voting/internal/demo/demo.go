// Package demo narrates the scenarios and holds the fake model's scripts.
package demo

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/parallel-voting/internal/repository"
	"prototypes/agent-patterns/workflows/parallel-voting/internal/service"
)

// Scripted verdicts per voter. F = FLAG, S = SAFE, ? = a reply that is not a
// vote. Columns are comments c1..c6. These are INVENTED to show how thresholds
// trade precision for recall; they say nothing about any real model.
var script = map[string]string{
	"literal": "FFSFSS",
	"context": "FSSSSS",
	"target":  "F?SSSF",
}

func scripted() *kit.Fake {
	items := repository.Sample().All()
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		for i, c := range items {
			if strings.Contains(req.Messages[0].Text, c.Text) {
				switch script[req.Agent][i] {
				case 'F':
					return kit.Say("FLAG")(req)
				case 'S':
					return kit.Say("SAFE")(req)
				}
			}
		}
		return kit.Say("Hmm, it depends.")(req)
	})
}

// Run collects votes once, then tries every threshold on them.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	live, err := opts.Select(scripted())
	if err != nil {
		return err
	}
	items := repository.Sample().All()
	budget := kit.NewBudget(kit.Limits{MaxCalls: len(items) * len(service.Voters)})
	model := kit.Limit(live, budget)

	tr.Section("Collect %d votes per comment (verdicts are scripted unless -live)", len(service.Voters))
	for _, v := range service.Voters {
		tr.Log(v.Name, "prompt", "%s", v.System)
	}
	tallies := make([]service.Tally, len(items))
	for i, c := range items {
		tallies[i] = service.Vote(ctx, model, c.Text)
		t := tallies[i]
		tr.Log(c.ID, "votes", "flag=%d safe=%d abstain=%d human=%v  %q", t.Flag, t.Safe, t.Abstain, c.Abusive, c.Text)
	}

	tr.Section("Same votes, three thresholds")
	for _, th := range []struct {
		name string
		k    int
	}{{"any (1 of 3)", 1}, {"majority (2 of 3)", 2}, {"unanimous (3 of 3)", 3}} {
		s := service.Evaluate(items, tallies, th.k)
		tr.Log("", "score", "%-18s precision=%.2f recall=%.2f (TP=%d FP=%d FN=%d undecided=%d)",
			th.name, s.Precision(), s.Recall(), s.TP, s.FP, s.FN, s.Undecided)
	}

	tr.Section("Failures voting handles, and one it cannot")
	for i, c := range items {
		if _, err := tallies[i].Flagged(2); err != nil {
			tr.Log(c.ID, "no-vote", "%v -> send to a human", err)
		}
		if c.Abusive && tallies[i].Flag == 0 {
			tr.Log(c.ID, "missed", "every valid vote was SAFE: voters that share a blind spot cannot outvote it")
		}
	}
	tr.Log("", "summary", "%s", budget)
	return nil
}
