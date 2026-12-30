// Command durable-execution crashes an agent twice and resumes it.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"prototypes/agent-patterns/control-and-runtime/durable-execution/internal/repository"
	"prototypes/agent-patterns/control-and-runtime/durable-execution/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// gateway stands for a payment provider that accepts idempotency keys.
type gateway struct {
	seen     map[string]string
	requests int
	charges  int
}

func (g *gateway) charge(key string) string {
	g.requests++
	if receipt, ok := g.seen[key]; ok {
		return receipt // same key: same answer, no second charge
	}
	g.charges++
	receipt := fmt.Sprintf("receipt-%d", g.charges)
	g.seen[key] = receipt
	return receipt
}

// refundFlow is the workflow. It reads like ordinary code; durability comes
// from Activity alone.
func refundFlow(ctx context.Context, r *service.Run, model kit.Model, pay *gateway, complaint string) (string, error) {
	ask := func(name, prompt string) (string, error) {
		return service.Activity(ctx, r, name, prompt, func(ctx context.Context, _ string) (string, error) {
			return kit.Ask(ctx, model, name, "Be brief.", prompt)
		})
	}
	summary, err := ask("summarise", "Summarise: "+complaint)
	if err != nil {
		return "", err
	}
	receipt, err := service.Activity(ctx, r, "charge", summary, func(_ context.Context, key string) (string, error) {
		return pay.charge(key), nil
	})
	if err != nil {
		return "", err
	}
	return ask("notify", "Write a note about "+summary+" with "+receipt)
}

func script() *kit.Fake {
	return kit.NewFake().
		On("summarise", kit.Say("double charge of 499")).
		On("notify", func(req kit.Request) (*kit.Response, error) {
			return kit.Say("Sent: " + req.Messages[0].Text)(req)
		})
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
	dir, err := os.MkdirTemp("", "durable-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	model, err := opts.Select(script()) // one script: replays must not consume it
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 6})
	model = kit.Traced(kit.Limit(model, budget), trace)
	pay := &gateway{seen: map[string]string{}}
	journal := repository.File{Path: filepath.Join(dir, "wf-1.jsonl")}
	const complaint = "I was billed 499 twice this month."

	attempt := func(title, crashAt, input string) error {
		trace.Section("%s", title)
		r, err := service.Open("wf-1", journal)
		if err != nil {
			return err
		}
		r.CrashAfterEffect = crashAt
		out, err := refundFlow(ctx, r, model, pay, input)
		if err != nil {
			fmt.Fprintln(w, "stopped:", err)
		} else {
			fmt.Fprintln(w, "result: ", out)
		}
		fmt.Fprintf(w, "this process: %d replayed, %d executed | gateway: %d requests, %d charges | %s\n",
			r.Replayed, r.Executed, pay.requests, pay.charges, budget)
		return nil
	}
	for _, s := range [][3]string{
		{"process 1: dies after charging, before writing that down", "charge", complaint},
		{"process 2: replays, repeats the charge with the same key", "", complaint},
		{"process 3: replay of a finished workflow costs nothing", "", complaint},
		{"changed input or code is detected, not silently mixed", "", "a different complaint"},
	} {
		if err := attempt(s[0], s[1], s[2]); err != nil {
			return err
		}
	}

	trace.Section("without durable state (journal and run id lost on restart) it pays again")
	naive := &gateway{seen: map[string]string{}}
	for i := 1; i <= 2; i++ {
		m, err := opts.Select(script())
		if err != nil {
			return err
		}
		r, err := service.Open(fmt.Sprintf("restart-%d", i), &repository.Memory{}) // state lost, new id
		if err != nil {
			return err
		}
		if _, err := refundFlow(ctx, r, m, naive, complaint); err != nil {
			fmt.Fprintln(w, "stopped:", err)
		}
	}
	fmt.Fprintf(w, "after one restart: %d charges\n", naive.charges)
	return nil
}
