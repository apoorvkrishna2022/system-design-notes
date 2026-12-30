package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/supervisor/internal/domain"
	"prototypes/agent-patterns/multi-agent/supervisor/internal/repository"
)

func TestDuplicateDelegationIsNotRunTwice(t *testing.T) {
	d := kit.Say(`{"next":"w","task":"t"}`)
	fake := kit.NewFake().On("supervisor", d, d, kit.Say(`{"next":"FINISH","answer":"ok"}`)).On("w", kit.Say("done"))
	led := repository.NewMemory()
	got, err := Supervisor{Model: fake, Workers: map[string]agent.Agent{"w": {Name: "w"}}, Ledger: led}.Run(context.Background(), "g")
	if err != nil || got != "ok" {
		t.Fatal(got, err)
	}
	if e := led.Entries(); len(e) != 2 || !e[1].Failed {
		t.Fatalf("second delegation should be rejected: %+v", e)
	}
}

func TestGarbageDecisionsStop(t *testing.T) {
	fake := kit.NewFake().Default(kit.Say("sure, I will help!"))
	_, err := Supervisor{Model: fake, Ledger: repository.NewMemory()}.Run(context.Background(), "g")
	if !errors.Is(err, domain.ErrStuck) || len(fake.Calls()) != 3 {
		t.Fatal(err, len(fake.Calls()))
	}
}
