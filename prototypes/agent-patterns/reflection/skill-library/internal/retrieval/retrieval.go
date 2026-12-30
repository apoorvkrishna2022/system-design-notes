// Package retrieval finds relevant skills by cosine similarity of word counts.
// Production systems use learned embeddings, which also match synonyms.
package retrieval

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"prototypes/agent-patterns/reflection/skill-library/internal/domain"
)

var stop = map[string]bool{"a": true, "an": true, "the": true, "to": true, "of": true, "and": true, "for": true, "into": true}

func vector(s string) map[string]float64 {
	v := map[string]float64{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if !stop[w] {
			v[w]++
		}
	}
	return v
}

// Cosine is the angle between two word-count vectors: 0 nothing shared, 1 same.
func Cosine(a, b string) float64 {
	x, y := vector(a), vector(b)
	var dot, nx, ny float64
	for w, c := range x {
		dot += c * y[w]
		nx += c * c
	}
	for _, c := range y {
		ny += c * c
	}
	if dot == 0 {
		return 0
	}
	return dot / math.Sqrt(nx*ny)
}

// Top returns up to k skills with any overlap, best first.
func Top(skills []domain.Skill, query string, k int) []domain.Skill {
	var out []domain.Skill
	for _, s := range skills {
		if Cosine(query, s.Description) > 0 {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return Cosine(query, out[i].Description) > Cosine(query, out[j].Description)
	})
	return out[:min(k, len(out))]
}
