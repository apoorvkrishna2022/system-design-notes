// Package service holds the hand-written bigram model and perplexity.
package service

import (
	"math"
	"strings"

	"prototypes/agent-patterns/evals/perplexity/internal/domain"
)

// Bigram is an add-k smoothed bigram language model: it stands in for the
// per-token probabilities an LLM API would return as log-probabilities.
type Bigram struct {
	K      float64
	vocab  map[string]bool // predictable tokens, including </s> and <unk>
	pair   map[[2]string]int
	before map[string]int
}

// Train counts bigrams. Words seen fewer than minCount times become <unk>.
func Train(sentences []string, k float64, minCount int) *Bigram {
	freq := map[string]int{}
	for _, s := range sentences {
		for _, w := range strings.Fields(strings.ToLower(s)) {
			freq[w]++
		}
	}
	m := &Bigram{K: k, vocab: map[string]bool{domain.EOS: true, domain.UNK: true}, pair: map[[2]string]int{}, before: map[string]int{}}
	for w, c := range freq {
		if c >= minCount {
			m.vocab[w] = true
		}
	}
	for _, s := range sentences {
		prev := domain.BOS
		for _, w := range m.Tokens(s) {
			m.pair[[2]string{prev, w}]++
			m.before[prev]++
			prev = w
		}
	}
	return m
}

// Tokens maps out-of-vocabulary words to <unk> and appends </s>.
func (m *Bigram) Tokens(s string) []string {
	var out []string
	for _, w := range strings.Fields(strings.ToLower(s)) {
		if !m.vocab[w] {
			w = domain.UNK
		}
		out = append(out, w)
	}
	return append(out, domain.EOS)
}

// Prob is P(w|prev) = (count(prev,w)+k) / (count(prev)+k*V).
func (m *Bigram) Prob(prev, w string) float64 {
	return (float64(m.pair[[2]string{prev, w}]) + m.K) / (float64(m.before[prev]) + m.K*float64(len(m.vocab)))
}

// LogProb returns the summed natural log probability and the token count.
func (m *Bigram) LogProb(s string) (sum float64, n int) {
	prev := domain.BOS
	for _, w := range m.Tokens(s) {
		sum += math.Log(m.Prob(prev, w))
		n++
		prev = w
	}
	return sum, n
}

// Perplexity is exp(-average log probability per token) over the whole set:
// roughly, how many equally likely choices the model faced at each step.
func (m *Bigram) Perplexity(sentences ...string) float64 {
	sum, n := 0.0, 0
	for _, s := range sentences {
		l, c := m.LogProb(s)
		sum, n = sum+l, n+c
	}
	if n == 0 {
		return math.NaN()
	}
	return math.Exp(-sum / float64(n))
}

// VocabSize is the number of predictable tokens.
func (m *Bigram) VocabSize() int { return len(m.vocab) }
