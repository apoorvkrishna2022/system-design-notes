// Command human-in-the-loop pauses an agent before risky actions.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/domain"
	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/repository"
	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const autoLimit = 500 // rupees; refunds up to this need no person

type refundArgs struct {
	Order  string `json:"order"`
	Amount int    `json:"amount"`
}

// ledger stands for the payment system.
type ledger struct{ paid []refundArgs }

func (l *ledger) tools() *kit.Registry {
	return kit.NewRegistry(kit.Tool{
		ToolDef: kit.ToolDef{Name: "refund", Description: "Refund rupees to an order.",
			Schema: kit.Object(map[string]kit.Schema{"order": kit.String("order id"), "amount": kit.Integer("rupees")}, "order", "amount")},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in refundArgs
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			if in.Amount < 1 || in.Amount > 10_000 {
				return "", fmt.Errorf("amount out of range: %d", in.Amount)
			}
			l.paid = append(l.paid, in)
			return fmt.Sprintf("refunded %d on %s", in.Amount, in.Order), nil
		},
	})
}

// policy fails closed: anything it cannot read needs a person.
func policy(c kit.ToolCall) bool {
	var in refundArgs
	if c.Name != "refund" || json.Unmarshal(c.Args, &in) != nil {
		return true
	}
	return in.Amount > autoLimit
}

func report(req kit.Request) (*kit.Response, error) {
	r := req.Messages[len(req.Messages)-1].ToolResults[0]
	return kit.Say("Outcome: " + r.Content)(req)
}

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	trace := kit.NewTrace(w)
	dir, err := os.MkdirTemp("", "hitl-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	book := &ledger{}

	// newAgent builds a fresh agent over the same file: a "new process".
	newAgent := func(steps ...kit.Step) (*service.Agent, error) {
		model, err := opts.Select(kit.NewFake(steps...))
		if err != nil {
			return nil, err
		}
		return service.New(kit.Traced(model, trace), book.tools(), policy,
			repository.NewFile(filepath.Join(dir, "runs.json"))), nil
	}
	call := func(order string, amount int) kit.Step {
		return kit.CallTools(kit.NewCall("refund", refundArgs{order, amount}))
	}

	for _, s := range []struct {
		id, title, task string
		propose         kit.Step
		decision        domain.Decision
	}{
		{"r1", "small refund runs without a person", "Refund 200 on order A1", call("A1", 200), domain.Decision{}},
		{"r2", "large refund waits, then is approved", "Refund 3000 on order B2", call("B2", 3000),
			domain.Decision{Approve: true, Reviewer: "asha"}},
		{"r3", "reviewer edits the amount", "Refund 4000 on order C3", call("C3", 4000),
			domain.Decision{Approve: true, Reviewer: "asha", Note: "policy caps damage claims at 1000",
				EditedArgs: []byte(`{"order":"C3","amount":1000}`)}},
		{"r4", "reviewer rejects", "Refund 9000 on order D4", call("D4", 9000),
			domain.Decision{Reviewer: "asha", Note: "no proof of purchase"}},
	} {
		trace.Section("%s", s.title)
		agent, err := newAgent(s.propose, report)
		if err != nil {
			return err
		}
		out, err := agent.Start(ctx, s.id, s.task)
		if err != nil {
			fmt.Fprintln(w, "stopped:", err)
			continue
		}
		if out.Waiting != nil {
			fmt.Fprintf(w, "PAUSED: %s %s is saved to disk; money moved so far: %d refunds\n",
				out.Waiting.Call.Name, out.Waiting.Call.Args, len(book.paid))
			agent, err = newAgent(report) // restart while waiting
			if err != nil {
				return err
			}
			if err := agent.Decide(s.id, s.decision); err != nil {
				return err
			}
			fmt.Fprintf(w, "reviewer %s: approve=%v %s\n", s.decision.Reviewer, s.decision.Approve, s.decision.Note)
			if out, err = agent.Resume(ctx, s.id); err != nil {
				fmt.Fprintln(w, "stopped:", err)
				continue
			}
			_, err = agent.Resume(ctx, s.id)
			fmt.Fprintf(w, "second resume refused: %v (%v)\n", errors.Is(err, domain.ErrState), err)
		}
		fmt.Fprintln(w, "answer:", out.Answer)
	}
	fmt.Fprintf(w, "\nledger: %+v\n", book.paid)
	return nil
}
