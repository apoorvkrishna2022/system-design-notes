package service

import (
	"errors"
	"math"
	"testing"

	"prototypes/agent-patterns/evals/arena-ranking/internal/domain"
	"prototypes/agent-patterns/evals/arena-ranking/internal/repository"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("got %v want %v", got, want)
	}
}

func repeat(a, b, aWins, bWins int) (v []domain.Vote) {
	for range aWins {
		v = append(v, domain.Vote{A: a, B: b, ScoreA: 1})
	}
	for range bWins {
		v = append(v, domain.Vote{A: a, B: b, ScoreA: 0})
	}
	return v
}

func TestEloSingleGame(t *testing.T) {
	r := Elo(2, []domain.Vote{{A: 0, B: 1, ScoreA: 1}}, 32)
	near(t, r[0], 1516, 1e-9)
	near(t, r[1], 1484, 1e-9)
}

// 3 wins to 1: p0/p1 = 3, i.e. 400*log10(3) rating points.
func TestBTTwoPlayers(t *testing.T) {
	p, err := BradleyTerry(2, repeat(0, 1, 3, 1))
	if err != nil {
		t.Fatal(err)
	}
	near(t, p[0]/p[1], 3, 1e-6)
	r := OnEloScale(p)
	near(t, r[0]-r[1], 400*math.Log10(3), 1e-6)
}

// Four-team example from the Wikipedia Bradley-Terry article.
func TestBTWikipedia(t *testing.T) {
	var v []domain.Vote
	v = append(v, repeat(0, 1, 2, 3)...) // A-B
	v = append(v, repeat(0, 3, 1, 4)...) // A-D
	v = append(v, repeat(1, 2, 5, 3)...) // B-C
	v = append(v, repeat(2, 3, 1, 3)...) // C-D
	p, err := BradleyTerry(4, v)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []float64{0.640, 1.043, 0.660, 2.270} {
		near(t, p[i], want, 0.002)
	}
}

func TestNoMLEAndTies(t *testing.T) {
	if _, err := BradleyTerry(2, repeat(0, 1, 3, 0)); !errors.Is(err, ErrNoMLE) {
		t.Fatal("undefeated player must be rejected", err)
	}
	p, err := BradleyTerry(2, []domain.Vote{{A: 0, B: 1, ScoreA: 0.5}})
	if err != nil {
		t.Fatal(err)
	}
	near(t, p[0], p[1], 1e-9)
}

func TestSimulationClaims(t *testing.T) {
	v := repository.NewMemory().All()
	wr := WinRate(4, v)
	p, err := BradleyTerry(4, v)
	if err != nil {
		t.Fatal(err)
	}
	if !(wr[2] > wr[1] && p[1] > p[2]) {
		t.Fatal("demo claim does not hold", wr, p)
	}
	lo, hi, _ := Bootstrap(4, v, 50, 2)
	for i, r := range OnEloScale(p) {
		if r < lo[i] || r > hi[i] {
			t.Errorf("point estimate %v outside [%v,%v]", r, lo[i], hi[i])
		}
	}
}
