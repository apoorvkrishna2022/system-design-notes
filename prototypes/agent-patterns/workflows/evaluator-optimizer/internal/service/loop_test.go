package service

import (
	"context"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func run(f *kit.Fake, check func(string) error) Outcome {
	o, err := Loop{Model: f, Check: check, PassScore: 8, MaxRounds: 4}.Run(context.Background(), "t")
	if err != nil {
		panic(err)
	}
	return o
}

func v(s string) kit.Step { return kit.Say(`{"score":` + s + `,"feedback":"fix-` + s + `"}`) }

func TestFeedbackAndDraftReachTheWriter(t *testing.T) {
	f := kit.NewFake().On("writer", kit.Say("one"), kit.Say("two")).On("evaluator", v("2"), v("9"))
	if o := run(f, nil); o.Reason != Passed {
		t.Fatal(o.Reason)
	}
	p := f.Calls()[2].Messages[0].Text
	if !strings.Contains(p, "one") || !strings.Contains(p, "fix-2") {
		t.Fatal(p)
	}
}

func TestStallKeepsBest(t *testing.T) {
	f := kit.NewFake().On("writer", kit.Say("a"), kit.Say("b"), kit.Say("c")).On("evaluator", v("6"), v("4"), v("3"))
	if o := run(f, nil); o.Reason != Stalled || o.Best.Draft != "a" {
		t.Fatal(o)
	}
}

func TestBadVerdictAndOutOfRangeNeverPass(t *testing.T) {
	f := kit.NewFake().On("writer", kit.Say("a"), kit.Say("b"), kit.Say("a")).On("evaluator", kit.Say("PASS"), v("99"))
	if o := run(f, nil); o.Reason != NoProgress || o.Best.Verdict.Score != 0 {
		t.Fatal(o)
	}
}

func TestCodeCheckSkipsTheJudge(t *testing.T) {
	f := kit.NewFake().On("writer", kit.Say("nothing")).Default(kit.Say("nothing"))
	run(f, SMSRules("A-1", 50))
	for _, c := range f.Calls() {
		if c.Agent == "evaluator" {
			t.Fatal("judge called on a draft that fails the code check")
		}
	}
}
