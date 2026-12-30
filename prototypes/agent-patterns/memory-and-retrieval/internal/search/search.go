// Package search holds hand-written retrieval: a tokenizer, a BM25 inverted
// index, a toy vector index and reciprocal rank fusion.
package search

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
)

// Hit is one search result. Scores are comparable only within one index.
type Hit struct {
	Doc   corpus.Doc
	Score float64
}

// Searcher is implemented by every index, so patterns can swap them.
type Searcher interface {
	Search(query string, k int) []Hit
}

var stopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields("a an and are as at be before by can do does for from how i if in is it its long many may me my no not of on or our so that the their them then there they this to up was we what when which while who why will with you your") {
		stopwords[w] = true
	}
}

// Tokenize lowercases, splits on anything that is not a letter or digit, drops
// stopwords and strips a plural "s" (a crude stand-in for stemming).
func Tokenize(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if stopwords[w] {
			continue
		}
		if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") {
			w = w[:len(w)-1]
		}
		out = append(out, w)
	}
	return out
}

// top sorts by score (ties by id, so runs are repeatable) and keeps k.
func top(hits []Hit, k int) []Hit {
	slices.SortFunc(hits, func(a, b Hit) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Doc.ID, b.Doc.ID))
	})
	return hits[:max(0, min(k, len(hits)))]
}

// Format renders hits as the "[id] text" lines that prompts use.
func Format(hits []Hit) string {
	var b strings.Builder
	for _, h := range hits {
		fmt.Fprintf(&b, "[%s] %s\n", h.Doc.ID, h.Doc.Text)
	}
	return b.String()
}

// IDs lists the document ids, for traces and tests.
func IDs(hits []Hit) []string {
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.Doc.ID
	}
	return out
}
