// Package retrieval has two rankers behind one interface, so that the effect of
// ranking on context precision is visible by swapping them.
package retrieval

import (
	"math"
	"slices"
	"strings"
	"unicode"

	"prototypes/agent-patterns/evals/rag-metrics/internal/domain"
)

// Retriever returns the best k chunks, best first.
type Retriever interface {
	Name() string
	Retrieve(query string, chunks []domain.Chunk, k int) []domain.Chunk
}

var stop = map[string]bool{"a": true, "an": true, "the": true, "to": true, "do": true, "i": true, "is": true, "of": true, "my": true, "how": true, "does": true, "and": true, "on": true, "are": true, "you": true, "can": true, "it": true, "have": true}

// Words lower-cases, splits on non-alphanumerics, drops stop words and strips a
// plural "s". Real systems use a proper stemmer.
func Words(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len(w) > 3 {
			w = strings.TrimSuffix(w, "s")
		}
		if !stop[w] {
			out = append(out, w)
		}
	}
	return out
}

// Count is the naive ranker: how many times any query word occurs. Long or
// keyword-stuffed text wins.
type Count struct{}

// Name implements Retriever.
func (Count) Name() string { return "keyword-count" }

// Retrieve implements Retriever.
func (Count) Retrieve(query string, chunks []domain.Chunk, k int) []domain.Chunk {
	q := Words(query)
	return top(chunks, k, func(c domain.Chunk) float64 {
		n := 0
		for _, w := range Words(c.Text) {
			if slices.Contains(q, w) {
				n++
			}
		}
		return float64(n)
	})
}

// BM25 weighs rare words more (idf), saturates repeats (k1) and penalises long
// chunks (b), which is why stuffing stops working.
type BM25 struct{}

// Name implements Retriever.
func (BM25) Name() string { return "bm25" }

// Retrieve implements Retriever.
func (BM25) Retrieve(query string, chunks []domain.Chunk, k int) []domain.Chunk {
	const k1, b = 1.2, 0.75
	df := map[string]int{}
	total := 0
	for _, c := range chunks {
		words := Words(c.Text)
		total += len(words)
		slices.Sort(words)
		for _, w := range slices.Compact(words) {
			df[w]++
		}
	}
	avg := float64(total) / float64(max(len(chunks), 1))
	q := Words(query)
	slices.Sort(q)
	q = slices.Compact(q)
	return top(chunks, k, func(c domain.Chunk) float64 {
		words := Words(c.Text)
		tf := map[string]float64{}
		for _, w := range words {
			tf[w]++
		}
		score := 0.0
		for _, w := range q {
			if tf[w] == 0 {
				continue
			}
			n := float64(df[w])
			idf := math.Log(1 + (float64(len(chunks))-n+0.5)/(n+0.5))
			score += idf * tf[w] * (k1 + 1) / (tf[w] + k1*(1-b+b*float64(len(words))/avg))
		}
		return score
	})
}

// top drops chunks scoring zero and breaks ties by ID so runs are repeatable.
func top(chunks []domain.Chunk, k int, score func(domain.Chunk) float64) []domain.Chunk {
	type hit struct {
		c domain.Chunk
		s float64
	}
	var hits []hit
	for _, c := range chunks {
		if s := score(c); s > 0 {
			hits = append(hits, hit{c, s})
		}
	}
	slices.SortFunc(hits, func(a, b hit) int {
		switch {
		case a.s > b.s:
			return -1
		case a.s < b.s:
			return 1
		}
		return strings.Compare(a.c.ID, b.c.ID)
	})
	out := make([]domain.Chunk, 0, k)
	for i := 0; i < len(hits) && i < k; i++ {
		out = append(out, hits[i].c)
	}
	return out
}
