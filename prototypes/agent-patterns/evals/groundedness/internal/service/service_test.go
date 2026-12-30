package service

import (
	"context"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

const src = "Refunds are available within 14 days. The plan does not include support."

func TestLexical(t *testing.T) {
	for claim, want := range map[string]bool{
		"Refunds are available within 14 days.": true,
		"Refunds are available within 30 days.": false,
		"The plan does include support.":        false,
		"Penguins can swim.":                    false,
	} {
		if got := Lexical(claim, src).Supported; got != want {
			t.Errorf("%q: supported=%v", claim, got)
		}
	}
}

func TestJudgeFailsClosed(t *testing.T) {
	for _, reply := range []string{`not json`, `{"supported":true,"quote":"invented."}`, `{"supported":true,"quote":""}`} {
		v, err := Judge(context.Background(), kit.NewFake(kit.Say(reply)), "c", src)
		if err != nil || v.Supported {
			t.Errorf("%s: %+v %v", reply, v, err)
		}
	}
	v, err := Judge(context.Background(), kit.NewFake(kit.Say(`{"supported":true,"quote":"Refunds are available within 14 days."}`)), "c", src)
	if err != nil || !v.Supported {
		t.Fatal(v, err)
	}
	if _, err := Judge(context.Background(), kit.NewFake(kit.StopWith(kit.StopMaxTokens, "{")), "c", src); err == nil {
		t.Fatal("truncated reply accepted")
	}
}
