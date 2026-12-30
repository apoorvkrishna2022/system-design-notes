package main

import (
	"context"
	"errors"
	"io"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestParseOrder(t *testing.T) {
	for _, bad := range []string{prose, badSKU, badTotal, "", "```", `{"customer":"a","items":[],"total":0}`} {
		if _, err := parseOrder(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	o, err := parseOrder(fenced)
	if err != nil || o.Total != 5197 {
		t.Fatalf("%+v %v", o, err)
	}
}

func TestRepairSendsTheError(t *testing.T) {
	f := kit.NewFake(kit.Say(badTotal), kit.Say(fenced))
	_, n, err := extract(context.Background(), f, email, 3)
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	msgs := f.Calls()[1].Messages
	if len(msgs) != 3 || msgs[2].Role != kit.RoleUser || msgs[2].Text == "" {
		t.Fatalf("history = %+v", msgs)
	}
}

func TestGivesUp(t *testing.T) {
	f := kit.NewFake().Default(kit.Say(prose))
	_, _, err := extract(context.Background(), f, email, 3)
	if !errors.Is(err, ErrUnrepairable) || len(f.Calls()) != 3 {
		t.Fatal(err, len(f.Calls()))
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
