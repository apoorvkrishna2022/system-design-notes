package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/parallel-voting/internal/domain"
)

func TestBadRepliesAbstain(t *testing.T) {
	f := kit.NewFake().On("literal", kit.Say("FLAG")).On("context", kit.Say("FLAG, obviously")).On("target", kit.Fail(errors.New("x")))
	got := Vote(context.Background(), f, "t")
	if got != (Tally{Flag: 1, Abstain: 2}) {
		t.Fatal(got)
	}
}

func TestThreshold(t *testing.T) {
	cases := []struct {
		t       Tally
		k       int
		flag    bool
		undecid bool
	}{
		{Tally{Flag: 2, Safe: 1}, 2, true, false},
		{Tally{Flag: 1, Safe: 2}, 2, false, false},
		{Tally{Flag: 1, Safe: 1, Abstain: 1}, 2, false, true},
		{Tally{Safe: 2, Abstain: 1}, 2, false, false}, // abstention cannot matter
		{Tally{Abstain: 3}, 1, false, true},
	}
	for _, c := range cases {
		flag, err := c.t.Flagged(c.k)
		if flag != c.flag || errors.Is(err, ErrNoQuorum) != c.undecid {
			t.Errorf("%+v k=%d: %v %v", c.t, c.k, flag, err)
		}
	}
}

func TestScore(t *testing.T) {
	items := []domain.Comment{{Abusive: true}, {Abusive: true}, {}}
	s := Evaluate(items, []Tally{{Flag: 3}, {Safe: 3}, {Flag: 3}}, 2)
	if s.Precision() != 0.5 || s.Recall() != 0.5 {
		t.Fatalf("%+v", s)
	}
}
