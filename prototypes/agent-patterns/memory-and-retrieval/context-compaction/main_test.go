package main

import (
	"context"
	"io"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestCompaction(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	head := r.History[0].Text
	if r.After >= r.Before || r.Restored != 1 || !strings.Contains(head, "never phone me") || !strings.Contains(head, "T-9") {
		t.Fatalf("%+v", r)
	}
}

func TestRefusedSummaryStillKeepsPins(t *testing.T) {
	out, _, err := compact(context.Background(), kit.NewFake(kit.StopWith(kit.StopRefusal, "no")), conversation())
	if err != nil || !strings.Contains(out[0].Text, "never phone me") || strings.Contains(out[0].Text, "\nno") {
		t.Fatal(out, err)
	}
}

// A pin must outlive the summary message that first carried it.
func TestPinsSurviveASecondCompaction(t *testing.T) {
	m := kit.NewFake(kit.Say("first summary"), kit.Say("second summary"))
	out, _, err := compact(context.Background(), m, conversation())
	if err != nil {
		t.Fatal(err)
	}
	out = append(out, conversation()[2:]...)
	out, _, err = compact(context.Background(), m, out)
	if err != nil || !strings.Contains(out[0].Text, "never phone me") {
		t.Fatalf("%q %v", out[0].Text, err)
	}
}
