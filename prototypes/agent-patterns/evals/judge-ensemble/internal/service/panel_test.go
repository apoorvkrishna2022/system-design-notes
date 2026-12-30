package service

import (
	"context"
	"errors"
	"math"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/judge-ensemble/internal/domain"
)

var members = []domain.Member{{Name: "a"}, {Name: "b"}, {Name: "c"}}

const yes, no = `{"defect":true}`, `{"defect":false}`

func TestOneMemberDownStillVotes(t *testing.T) {
	f := kit.NewFake().On("a", kit.Say(yes)).On("b", kit.Say(yes)).On("c", kit.Fail(errors.New("503")))
	v, err := New(f, members).Votes(context.Background(), domain.Item{ID: "1"})
	if err != nil || v[2] != domain.Abstain || Quorum(2, Majority)(v) != domain.DecideFlag {
		t.Fatal(v, err)
	}
}

func TestBudgetIsFatal(t *testing.T) {
	m := kit.Limit(kit.NewFake().Default(kit.Say(no)), kit.NewBudget(kit.Limits{MaxCalls: 2}))
	if _, err := New(m, members).Votes(context.Background(), domain.Item{}); !errors.Is(err, kit.ErrBudget) {
		t.Fatal(err)
	}
}

func TestRules(t *testing.T) {
	f, c, a := domain.Flag, domain.Clean, domain.Abstain
	for _, tc := range []struct {
		rule  Rule
		votes []domain.Vote
		want  domain.Decision
	}{
		{Majority, []domain.Vote{f, c, a}, domain.Escalate},
		{Majority, []domain.Vote{f, f, c}, domain.DecideFlag},
		{AnyFlag, []domain.Vote{c, c, f}, domain.DecideFlag},
		{AnyFlag, []domain.Vote{a, a, a}, domain.Escalate},
		{Unanimous, []domain.Vote{c, c, f}, domain.Escalate},
		{Quorum(2, Majority), []domain.Vote{c, a, a}, domain.Escalate},
	} {
		if got := tc.rule(tc.votes); got != tc.want {
			t.Errorf("%v: got %s want %s", tc.votes, got, tc.want)
		}
	}
}

func TestErrorCorrelation(t *testing.T) {
	a := []bool{true, false, true, false}
	if got := ErrorCorrelation(a, a); math.Abs(got-1) > 1e-9 {
		t.Error(got)
	}
	if got := ErrorCorrelation(a, []bool{true, true, false, false}); math.Abs(got) > 1e-9 {
		t.Error(got)
	}
}
