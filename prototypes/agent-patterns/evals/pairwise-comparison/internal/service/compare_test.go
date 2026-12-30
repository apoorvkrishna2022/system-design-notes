package service

import (
	"context"
	"math"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/pairwise-comparison/internal/domain"
)

var pairs = []domain.Pair{{ID: "1", Question: "q", Baseline: "old", Candidate: "new"}}

// firstWins is a judge with total position bias.
func firstWins() *kit.Fake { return kit.NewFake().Default(kit.Say(`{"winner":"A"}`)) }

func TestSwapCancelsTotalPositionBias(t *testing.T) {
	c := New(firstWins())
	naive, err := c.Fixed(context.Background(), pairs)
	if err != nil || naive.Wins != 1 {
		t.Fatal(naive, err)
	}
	sw, err := c.Swapped(context.Background(), pairs)
	if err != nil || sw.Ties != 1 || sw.Wins != 0 || sw.Consistent != 0 {
		t.Fatal(sw, err)
	}
}

func TestSwapKeepsRealPreference(t *testing.T) {
	f := kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		if strings.Contains(req.Messages[0].Text, "<answer_a>new") {
			return kit.Say(`{"winner":"A"}`)(req)
		}
		return kit.Say(`{"winner":"B"}`)(req)
	})
	sw, err := New(f).Swapped(context.Background(), pairs)
	if err != nil || sw.Wins != 1 || sw.Consistent != 1 {
		t.Fatal(sw, err)
	}
}

func TestUnreadableIsNotATie(t *testing.T) {
	sw, err := New(kit.NewFake().Default(kit.Say("A is better"))).Swapped(context.Background(), pairs)
	if err != nil || sw.Invalid != 1 || sw.Ties != 0 {
		t.Fatal(sw, err)
	}
}

func TestSignTest(t *testing.T) {
	for _, c := range []struct {
		w, l int
		want float64
	}{{0, 0, 1}, {5, 5, 1}, {10, 0, 2.0 / 1024}, {8, 2, 112.0 / 1024}} {
		if got := SignTest(c.w, c.l); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("SignTest(%d,%d)=%v want %v", c.w, c.l, got, c.want)
		}
	}
}
