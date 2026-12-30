package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestOrderStableAndVerdict(t *testing.T) {
	f := kit.NewFake().On("security", kit.Say("ISSUE: a")).On("performance", kit.Say("OK")).On("errors", kit.Say("OK"))
	r := Review(context.Background(), f, "d", 3)
	for i, s := range Sections {
		if r.Findings[i].Section != s.Name {
			t.Fatalf("order: %v", r.Findings)
		}
	}
	if r.Verdict() != "CHANGES REQUESTED" {
		t.Fatal(r.Verdict())
	}
}

func TestFailureOrBadFormatIsNeverApproval(t *testing.T) {
	for _, bad := range []kit.Step{kit.Fail(errors.New("x")), kit.Say("looks great!"), kit.StopWith(kit.StopRefusal, "")} {
		f := kit.NewFake().On("security", kit.Say("OK")).On("performance", kit.Say("OK")).On("errors", bad)
		if v := Review(context.Background(), f, "d", 2).Verdict(); v != "INCOMPLETE" {
			t.Fatal(v)
		}
	}
}
