package search

import (
	"math"

	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
)

// BM25 is a keyword index. It maps each term to the documents holding it (an
// inverted index), so a query only touches documents that share a word.
type BM25 struct {
	docs     []corpus.Doc
	lengths  []int
	postings map[string]map[int]int // term -> doc number -> times it occurs
	avgLen   float64
}

// NewBM25 indexes title and text.
func NewBM25(docs []corpus.Doc) *BM25 {
	ix := &BM25{docs: docs, lengths: make([]int, len(docs)), postings: map[string]map[int]int{}}
	total := 0
	for i, d := range docs {
		terms := Tokenize(d.Title + " " + d.Text)
		ix.lengths[i] = len(terms)
		total += len(terms)
		for _, t := range terms {
			if ix.postings[t] == nil {
				ix.postings[t] = map[int]int{}
			}
			ix.postings[t][i]++
		}
	}
	if len(docs) > 0 {
		ix.avgLen = float64(total) / float64(len(docs))
	}
	return ix
}

// Search scores with BM25: a rare term counts for more (idf), repeating a term
// helps less each time (k1), and long documents are discounted (b).
func (ix *BM25) Search(query string, k int) []Hit {
	const k1, b = 1.2, 0.75
	scores := map[int]float64{}
	seen := map[string]bool{}
	for _, t := range Tokenize(query) {
		post := ix.postings[t]
		if seen[t] || len(post) == 0 {
			continue
		}
		seen[t] = true
		n, df := float64(len(ix.docs)), float64(len(post))
		idf := math.Log(1 + (n-df+0.5)/(df+0.5))
		for doc, count := range post {
			tf := float64(count)
			norm := k1 * (1 - b + b*float64(ix.lengths[doc])/ix.avgLen)
			scores[doc] += idf * tf * (k1 + 1) / (tf + norm)
		}
	}
	hits := make([]Hit, 0, len(scores))
	for doc, s := range scores {
		hits = append(hits, Hit{ix.docs[doc], s})
	}
	return top(hits, k)
}
