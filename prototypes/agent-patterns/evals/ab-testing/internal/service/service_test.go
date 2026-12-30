package service

import (
	"fmt"
	"math"
	"testing"

	"prototypes/agent-patterns/evals/ab-testing/internal/domain"
	"prototypes/agent-patterns/evals/ab-testing/internal/repository"
)

func TestAssignIsStickyAndBalanced(t *testing.T) {
	b := 0
	for i := range 10000 {
		id := fmt.Sprint(i)
		v := Assign("e", id, 0.5)
		if v != Assign("e", id, 0.5) {
			t.Fatal("not sticky")
		}
		if v == "B" {
			b++
		}
	}
	if b < 4700 || b > 5300 {
		t.Fatal(b)
	}
}

func TestAnalyze(t *testing.T) {
	r := Analyze(domain.Arm{Users: 1000, Successes: 500}, domain.Arm{Users: 1000, Successes: 550}, 0.5)
	if math.Abs(r.P-0.0253) > 0.001 || Decide(r) != "ship B" {
		t.Fatalf("%+v", r)
	}
	if Analyze(domain.Arm{}, domain.Arm{}, 0.5).P != 1 {
		t.Fatal("no data must be inconclusive")
	}
	if SRM(1000, 800, 0.5) > 0.001 || SRM(1000, 1010, 0.5) < 0.5 {
		t.Fatal("SRM")
	}
}

func TestRepeatUserCountsOnce(t *testing.T) {
	m := repository.NewMemory()
	if !m.Record("u", "A", true) || m.Record("u", "A", true) || m.Arm("A").Users != 1 {
		t.Fatal("duplicate counted")
	}
}

func TestPeekingInflatesFalsePositives(t *testing.T) {
	once, many := Peek(500, 1, 500, 0.05, 3), Peek(500, 10, 50, 0.05, 3)
	if once > 0.09 || many < 2*once {
		t.Fatal(once, many)
	}
}

func TestSampleRatioMismatchVoidsAWin(t *testing.T) {
	a := domain.Arm{Users: 2000, Successes: 1000}
	b := domain.Arm{Users: 1700, Successes: 1200} // a clear "win", but 300 users are missing
	r := Analyze(a, b, 0.5)
	if got := Decide(r); r.P >= 0.05 || got != "invalid: sample ratio mismatch, fix the experiment" {
		t.Fatalf("decide %q, p=%v srm=%v", got, r.P, r.SRMP)
	}
}
