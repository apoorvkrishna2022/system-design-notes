package service

import (
	"math"
	"testing"

	"prototypes/agent-patterns/evals/perplexity/internal/domain"
	"prototypes/agent-patterns/evals/perplexity/internal/repository"
)

func near(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("got %v want %v", got, want)
	}
}

// Train "a b", k=1: V={a,b,</s>,<unk>}=4, each step (1+1)/(1+4)=0.4 -> PP 2.5.
func TestByHand(t *testing.T) {
	m := Train([]string{"a b"}, 1, 1)
	near(t, m.Prob("a", "b"), 0.4)
	near(t, m.Perplexity("a b"), 2.5)
}

// With no counts at all every token has 1/V, so perplexity equals V.
func TestUniformEqualsVocab(t *testing.T) {
	m := Train(nil, 1, 1)
	near(t, m.Perplexity("x y z"), 2)
}

func TestDistributionSumsToOne(t *testing.T) {
	m := Train(repository.NewMemory().Train(), 0.1, 1)
	for _, prev := range []string{domain.BOS, "the", domain.UNK} {
		sum := 0.0
		for w := range m.vocab {
			sum += m.Prob(prev, w)
		}
		near(t, sum, 1)
	}
}

func TestVocabularyTrap(t *testing.T) {
	if Train(repository.NewMemory().Train(), 0.1, 100).Perplexity(repository.NewMemory().HeldOut()...) >= Train(repository.NewMemory().Train(), 0.1, 1).Perplexity(repository.NewMemory().HeldOut()...) {
		t.Fatal("demo claim does not hold")
	}
}

func TestSmoothingUnseenBigram(t *testing.T) {
	c := repository.NewMemory().Train()
	if Train(c, 1e-9, 1).Perplexity("the server sent an error") <= Train(c, 0.1, 1).Perplexity("the server sent an error") {
		t.Fatal("near-zero smoothing must be punished by an unseen bigram")
	}
}
