package service

import (
	"math"
	"testing"

	"prototypes/agent-patterns/evals/contamination-check/internal/domain"
)

func TestOverlapAndCanary(t *testing.T) {
	c := domain.Corpus{"a b c d e f", "XYZ-1"}
	if NGramOverlap("a b c d", c, 3) != 1 || NGramOverlap("d c b a", c, 3) != 0 || NGramOverlap("a", c, 3) != 0 {
		t.Fatal("overlap")
	}
	if !HasCanary(c, "XYZ-1") || HasCanary(c, "") {
		t.Fatal("canary")
	}
}

func TestMcNemar(t *testing.T) {
	for _, x := range []struct {
		b, c int
		want float64
	}{{0, 0, 1}, {5, 0, 0.0625}, {3, 3, 1}, {8, 1, 20.0 / 512}} {
		if got := McNemar(x.b, x.c); math.Abs(got-x.want) > 1e-9 {
			t.Error(x.b, x.c, got)
		}
	}
}
