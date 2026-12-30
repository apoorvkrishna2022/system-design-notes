package main

import (
	"context"
	"errors"
	"io"
	"testing"

	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/domain"
	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/repository"
	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestFiltersAndDeadLetter(t *testing.T) {
	store := repository.NewMemory()
	f := script()
	a := &service.Agent{Self: self, PerSender: 2, Model: f, Inbox: store, Seen: store}
	events := make(chan domain.Event, len(stream))
	for _, e := range stream {
		events <- e
	}
	close(events)
	if err := a.Run(context.Background(), events); err != nil {
		t.Fatal(err)
	}
	want := service.Stats{Handled: 5, Duplicate: 1, Own: 1, Throttled: 1, DeadLetter: 1, Ignored: 3}
	if a.Stats != want {
		t.Fatalf("%+v", a.Stats)
	}
	if len(f.Calls()) != 7 || len(store.List()) != 3 {
		t.Fatal(len(f.Calls()), store.List())
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a := &service.Agent{}
	if err := a.Run(ctx, make(chan domain.Event)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
