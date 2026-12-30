// Package service implements the contamination checks.
package service

import (
	"context"
	"math"
	"strings"

	"prototypes/agent-patterns/evals/contamination-check/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func words(s string) []string { return strings.Fields(strings.ToLower(s)) }

// NGramOverlap is the share of the item's n-word sequences found in any one
// corpus document.
func NGramOverlap(item string, corpus domain.Corpus, n int) float64 {
	w := words(item)
	if n <= 0 || len(w) < n {
		return 0
	}
	grams := map[string]bool{}
	for _, doc := range corpus {
		d := words(doc)
		for i := 0; i+n <= len(d); i++ {
			grams[strings.Join(d[i:i+n], " ")] = true
		}
	}
	hit := 0
	for i := 0; i+n <= len(w); i++ {
		if grams[strings.Join(w[i:i+n], " ")] {
			hit++
		}
	}
	return float64(hit) / float64(len(w)-n+1)
}

// HasCanary searches the corpus for the marker.
func HasCanary(corpus domain.Corpus, canary string) bool {
	for _, d := range corpus {
		if canary != "" && strings.Contains(d, canary) {
			return true
		}
	}
	return false
}

// Paired counts, over items, who got what right.
type Paired struct{ N, Original, Variant, OnlyOriginal, OnlyVariant int }

// Probe asks each question and its variant.
func Probe(ctx context.Context, m kit.Model, items []domain.Item) (Paired, error) {
	p := Paired{N: len(items)}
	right := func(q, want string) (bool, error) {
		out, err := kit.Ask(ctx, m, "subject", "Answer with the number only.", q)
		return strings.TrimSpace(out) == want, err
	}
	for _, it := range items {
		a, err := right(it.Question, it.Answer)
		if err != nil {
			return p, err
		}
		b, err := right(it.VariantQuestion, it.VariantAnswer)
		if err != nil {
			return p, err
		}
		if a {
			p.Original++
		}
		if b {
			p.Variant++
		}
		if a && !b {
			p.OnlyOriginal++
		}
		if b && !a {
			p.OnlyVariant++
		}
	}
	return p, nil
}

// McNemar is the exact two-sided p-value for paired yes/no results: if neither
// version were easier, each disagreement would be a fair coin flip.
func McNemar(b, c int) float64 {
	n := b + c
	if n == 0 {
		return 1
	}
	term, tail := math.Pow(0.5, float64(n)), 0.0
	for k := 0; k <= min(b, c); k++ {
		tail += term
		term *= float64(n-k) / float64(k+1)
	}
	return min(1, 2*tail)
}
