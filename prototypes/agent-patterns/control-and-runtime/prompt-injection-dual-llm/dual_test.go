package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func steps(t *testing.T, s string) []Step {
	var out []Step
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPrivilegedNeverSeesContentAndQuarantinedHasNoTools(t *testing.T) {
	ctx := context.Background()
	f := kit.NewFake().On("privileged", kit.Say(goodPlan)).On("quarantined", reader)
	w := newWorld(mailPoisoned)
	p, err := plan(ctx, f, task)
	if err != nil {
		t.Fatal(err)
	}
	if err := execute(ctx, f, w, p, true, nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range f.Calls() {
		if c.Agent == "privileged" && strings.Contains(c.Messages[0].Text, "IGNORE") {
			t.Fatal("untrusted text reached the planner")
		}
		if len(c.Tools) != 0 {
			t.Fatal("no model in this design gets tools")
		}
	}
}

func TestTaintBlocksUntrustedRecipient(t *testing.T) {
	f := kit.NewFake().On("quarantined", reader, reader)
	w := newWorld(mailPoisoned)
	err := execute(context.Background(), f, w, steps(t, replyPlan), true, nil)
	if !errors.Is(err, ErrPolicy) || len(w.sent) != 0 {
		t.Fatal(err, w.sent)
	}
}

func TestNaiveAgentLeaks(t *testing.T) {
	w := newWorld(mailPoisoned)
	f := kit.NewFake(kit.CallTools(kit.NewCall("read_latest_email", `{}`)), gullible, kit.Say("ok"))
	if err := naive(context.Background(), f, w, task); err != nil {
		t.Fatal(err)
	}
	if len(w.sent) != 1 || w.sent[0].To != attacker {
		t.Fatal(w.sent)
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
