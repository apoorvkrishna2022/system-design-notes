// Package repository holds what the model can retrieve from and remember into.
package repository

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
)

// Doc is one retrievable passage.
type Doc struct{ ID, Text string }

// Documents is the retrieval interface. In production this is a search engine
// or a vector database.
type Documents interface {
	Search(query string, k int) []Doc
}

// Index is a small inverted index: word -> documents containing it.
type Index struct {
	docs     []Doc
	postings map[string][]int
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// NewIndex builds the index once.
func NewIndex(docs ...Doc) *Index {
	ix := &Index{docs: docs, postings: map[string][]int{}}
	for i, d := range docs {
		ws := words(d.Text)
		slices.Sort(ws)
		for _, w := range slices.Compact(ws) {
			ix.postings[w] = append(ix.postings[w], i)
		}
	}
	return ix
}

// Search scores by inverse document frequency: a word found in few documents
// says more about relevance than a word found in all of them.
func (ix *Index) Search(query string, k int) []Doc {
	score := map[int]float64{}
	for _, w := range words(query) {
		hits := ix.postings[w]
		for _, i := range hits {
			score[i] += math.Log(1 + float64(len(ix.docs))/float64(len(hits)))
		}
	}
	ids := make([]int, 0, len(score))
	for i := range score {
		ids = append(ids, i)
	}
	slices.SortFunc(ids, func(a, b int) int { return cmp.Or(cmp.Compare(score[b], score[a]), a-b) })
	var out []Doc
	for _, i := range ids[:max(0, min(k, len(ids)))] {
		out = append(out, ix.docs[i])
	}
	return out
}
