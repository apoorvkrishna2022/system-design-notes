package main

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestBadCallsBecomeErrorResults(t *testing.T) {
	s := scenarios()[1]
	answer, err := runAgent(context.Background(), s.fake, shopTools(), s.question)
	if err != nil || !strings.Contains(answer, "2998") {
		t.Fatalf("answer %q, err %v", answer, err)
	}
	last := s.fake.Calls()[len(s.fake.Calls())-1].Messages
	errCount := 0
	for _, m := range last {
		for _, r := range m.ToolResults {
			if r.IsError {
				errCount++
			}
		}
	}
	if errCount != 3 {
		t.Fatalf("error results = %d, want 3", errCount)
	}
}

func TestRepeatedCallStops(t *testing.T) {
	s := scenarios()[2]
	_, err := runAgent(context.Background(), s.fake, shopTools(), s.question)
	if !errors.Is(err, ErrStuck) {
		t.Fatalf("err = %v", err)
	}
	if n := len(s.fake.Calls()); n != maxRepeats {
		t.Fatalf("calls = %d", n)
	}
}

func TestTruncatedReplyRunsNothing(t *testing.T) {
	_, err := runAgent(context.Background(), kit.NewFake(kit.StopWith(kit.StopMaxTokens, "")), shopTools(), "q")
	if !errors.Is(err, kit.ErrTruncated) {
		t.Fatalf("err = %v", err)
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
