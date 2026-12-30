// Command event-driven-ambient runs an agent that is woken by events.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/domain"
	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/repository"
	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const self = "assistant@me.example"

var stream = []domain.Event{
	{ID: "e1", From: "shop@deals.example", Subject: "50% off socks"},
	{ID: "e2", From: "boss@work.example", Subject: "Need the Q3 numbers today"},
	{ID: "e2", From: "boss@work.example", Subject: "Need the Q3 numbers today"}, // redelivered
	{ID: "e3", From: "friend@home.example", Subject: "Dinner Saturday or Sunday?"},
	{ID: "e4", From: self, Subject: "Re: Dinner"}, // the agent's own reply coming back
	{ID: "e5", From: "bot@loop.example", Subject: "ping 1"},
	{ID: "e6", From: "bot@loop.example", Subject: "ping 2"},
	{ID: "e7", From: "bot@loop.example", Subject: "ping 3"},
	{ID: "e8", From: "bank@bank.example", Subject: "Statement ready"},
}

func script() *kit.Fake {
	say := func(a, text string) kit.Step { return kit.Say(fmt.Sprintf(`{"action":%q,"text":%q}`, a, text)) }
	return kit.NewFake(
		say("ignore", ""),
		say("review", "Draft: Q3 numbers attached by 5pm."),
		say("question", "Saturday or Sunday for dinner?"),
		say("ignore", ""),
		say("ignore", ""),
		kit.Say("I think this is important!"), say("delete_everything", ""), // both unusable
	)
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
	model, err := opts.Select(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 12})
	store := repository.NewMemory()
	agent := &service.Agent{Self: self, PerSender: 2, Model: kit.Traced(kit.Limit(model, budget), trace),
		Inbox: store, Seen: store, Trace: trace}

	trace.Section("events arrive")
	events := make(chan domain.Event) // unbuffered: a slow agent slows the source
	go func() {
		defer close(events)
		for _, e := range stream {
			select {
			case events <- e:
			case <-ctx.Done():
				return
			}
		}
	}()
	if err := agent.Run(ctx, events); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	trace.Section("agent inbox (what the person sees)")
	for _, i := range store.List() {
		fmt.Fprintf(w, "  %-8s %s  %s\n", i.Kind, i.EventID, i.Text)
	}
	fmt.Fprintf(w, "\n%d deliveries: %+v\n%s\n", len(stream), agent.Stats, budget)
	return nil
}
