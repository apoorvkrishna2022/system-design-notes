// Package demo narrates the memory evaluation.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/memory-recall-update/internal/domain"
	"prototypes/agent-patterns/evals/memory-recall-update/internal/repository"
	"prototypes/agent-patterns/evals/memory-recall-update/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// reader is the scripted stand-in for the answering model. Its whole policy is
// "repeat the values in the memory lines, else say unknown", so every
// difference between stores below comes from what the store retrieved.
func reader(req kit.Request) (*kit.Response, error) {
	var values []string
	for _, line := range strings.Split(req.Messages[0].Text, "\n") {
		if rest, ok := strings.CutPrefix(line, "memory: "); ok {
			_, v, _ := strings.Cut(rest, " = ")
			values = append(values, v)
		}
	}
	answer := domain.Unknown
	if len(values) > 0 {
		answer = strings.Join(values, ", ")
	}
	return kit.Say(answer)(req)
}

// Script is the fake model. The writer makes one realistic mistake: it saves
// small talk as a fact.
func Script() *kit.Fake {
	return kit.NewFake().Default(reader).On("writer",
		kit.Say("set|ana|city|Pune\nset|ana|dog|Biscuit"),
		kit.Say("set|ana|job|baker\nset|ana|phone|555-0100\nset|ana|weather|lovely"),
		kit.Say("set|ana|city|Lisbon"),
		kit.Say("set|ana|job|teacher\nforget|ana|phone"),
	)
}

var categories = []string{domain.Extraction, domain.MultiSession, domain.Update, domain.Temporal, domain.Abstention, domain.Forgetting}

// Run prints the demonstration.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	model, err := opts.Select(Script())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 60})
	model = kit.Limit(model, budget)
	trace := kit.NewTrace(w)
	sessions := repository.Sessions()

	trace.Section("1. Write: what gets saved from each session")
	ops, err := service.Extract(ctx, model, sessions)
	if err != nil {
		return err
	}
	for i, s := range sessions {
		trace.Log("writer", "session", "%s", s.Text)
		for _, op := range ops[i] {
			verb := "set " + op.Key.String() + " = " + op.Value
			if op.Forget {
				verb = "forget " + op.Key.String()
			}
			trace.Log("writer", "op", "%s", verb)
		}
	}
	p, r := service.WriteScore(sessions, ops)
	fmt.Fprintf(w, "write precision %.2f, recall %.2f\n", p, r)

	stores := []repository.Memory{&repository.AppendOnly{}, repository.NewOverwrite(), repository.NewVersioned()}
	all := map[string][]service.Result{}
	trace.Section("2. Retrieve and read: every question against every store")
	for _, store := range stores {
		rs, err := service.Run(ctx, model, store, ops, repository.Questions())
		if err != nil {
			return err
		}
		all[store.Name()] = rs
		for _, res := range rs {
			if !res.Correct {
				why := "reader failed"
				if !res.RetrOK {
					why = "retrieval failed"
				}
				trace.Log(store.Name(), "wrong", "%s -> %q, want %q (%s, stale=%v)",
					res.Question.Text, res.Answer, res.Question.Want, why, res.Stale)
			}
		}
	}

	trace.Section("3. Accuracy by memory ability")
	fmt.Fprintf(w, "%-18s", "category")
	for _, s := range stores {
		fmt.Fprintf(w, "%-13s", s.Name())
	}
	fmt.Fprintln(w)
	for _, c := range append(categories, "") {
		label := c
		if c == "" {
			label = "ALL"
		}
		fmt.Fprintf(w, "%-18s", label)
		for _, s := range stores {
			ok, n := service.Accuracy(all[s.Name()], c)
			fmt.Fprintf(w, "%-13s", fmt.Sprintf("%d/%d", ok, n))
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "\nappend-only gets temporal right by luck: it returns the oldest record for every question.")
	fmt.Fprintln(w, "\nnaive eval (recall of a fact that never changes):")
	for _, s := range stores {
		ok, n := service.Accuracy(all[s.Name()], domain.Extraction)
		fmt.Fprintf(w, "  %-12s %d/%d  <- cannot tell the stores apart\n", s.Name(), ok, n)
	}
	fmt.Fprintln(w, budget)
	return nil
}
