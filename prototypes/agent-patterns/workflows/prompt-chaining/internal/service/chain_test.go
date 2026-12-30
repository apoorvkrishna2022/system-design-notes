package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestRetryCarriesTheGateReason(t *testing.T) {
	fake := kit.NewFake(kit.Say("- one"), kit.Say("- one\n- breaking: x"), kit.Say("draft"), kit.Say("sms"))
	done, err := Chain{Model: fake, Steps: ReleaseNotes()}.Run(context.Background(), "in")
	if err != nil || len(done) != 3 || done[0].Attempts != 2 {
		t.Fatalf("done=%v err=%v", done, err)
	}
	calls := fake.Calls()
	if got := calls[1].Messages[0].Text; !strings.Contains(got, "need at least 2 bullets") {
		t.Fatalf("retry prompt lacks reason: %q", got)
	}
	if got := calls[2].Messages[0].Text; !strings.Contains(got, "breaking: x") {
		t.Fatalf("step 2 did not receive step 1's output: %q", got)
	}
}

func TestFailedGateStopsTheChain(t *testing.T) {
	fake := kit.NewFake(kit.Say("no bullets"), kit.Say("still none"))
	done, err := Chain{Model: fake, Steps: ReleaseNotes()}.Run(context.Background(), "in")
	if !errors.Is(err, ErrGate) || len(done) != 0 || len(fake.Calls()) != 2 {
		t.Fatalf("done=%v err=%v calls=%d", done, err, len(fake.Calls()))
	}
}

func TestTruncatedReplyIsNotPassedOn(t *testing.T) {
	fake := kit.NewFake(kit.StopWith(kit.StopMaxTokens, "- a\n- breaking"))
	_, err := Chain{Model: fake, Steps: ReleaseNotes()}.Run(context.Background(), "in")
	if !errors.Is(err, kit.ErrTruncated) {
		t.Fatalf("err=%v", err)
	}
}
