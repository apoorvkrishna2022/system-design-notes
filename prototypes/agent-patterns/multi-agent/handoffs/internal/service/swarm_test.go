package service

import (
	"context"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/handoffs/internal/repository"
)

func peers() map[string]Peer {
	return map[string]Peer{"a": {Handoffs: []string{"b"}}, "b": {Handoffs: []string{"a"}}}
}

func to(n string) kit.Step { return kit.CallTools(kit.NewCall("transfer_to_"+n, "{}")) }

func TestPingPongEscalatesAndStaysEscalated(t *testing.T) {
	fake := kit.NewFake(to("b"), to("a"), to("b"), to("a"))
	s := Swarm{Model: fake, Peers: peers(), Entry: "a", Sessions: repository.NewMemory()}
	for range 2 {
		got, err := s.Handle(context.Background(), "1", "help")
		if err != nil || got != HumanReply {
			t.Fatal(got, err)
		}
	}
	if len(fake.Calls()) != 4 {
		t.Fatalf("escalated session must not call the model again: %d", len(fake.Calls()))
	}
}

func TestActiveAgentIsRememberedAndForbiddenTargetRefused(t *testing.T) {
	fake := kit.NewFake(to("b"), kit.Say("hi"), to("zed"), kit.Say("still b"))
	store := repository.NewMemory()
	s := Swarm{Model: fake, Peers: peers(), Entry: "a", Sessions: store}
	s.Handle(context.Background(), "1", "x")
	s.Handle(context.Background(), "1", "y")
	sess, _ := store.Load("1")
	if sess.Active != "b" || fake.Calls()[2].Agent != "b" {
		t.Fatalf("active=%s", sess.Active)
	}
}
