package search

import (
	"math"

	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
)

const dims = 512

// concepts is a tiny hand-made synonym table. A real embedding model LEARNS
// that these words mean similar things; we cannot train one here, so the table
// plays that role. It is the only "semantic" knowledge in the vector index.
var concepts = map[string]string{
	"refund": "money-back", "reimbursement": "money-back", "repayment": "money-back",
	"noise": "sound", "sound": "sound", "rattle": "sound", "grinding": "sound", "loud": "sound",
	"battery": "power-cell", "accumulator": "power-cell",
	"charge": "recharge", "charging": "recharge", "recharge": "recharge",
	"broken": "fault", "failed": "fault", "error": "fault", "fault": "fault",
	"guarantee": "warranty", "warranty": "warranty", "coverage": "warranty", "cover": "warranty",
	"internet": "network", "wifi": "network", "wi": "network", "network": "network",
}

// Vector is one document or query as a unit-length list of numbers.
type Vector [dims]float64

// hash is FNV-1a, written out: it picks the dimension a feature lands in.
func hash(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	return h
}

// Embed adds each word, its concept and its letter trigrams (which catch
// near-spellings) into hashed dimensions, then normalises to length 1.
func Embed(text string) Vector {
	var v Vector
	add := func(f string, w float64) { v[hash(f)%dims] += w }
	for _, t := range Tokenize(text) {
		add("w:"+t, 1)
		if c, ok := concepts[t]; ok {
			add("c:"+c, 2)
		}
		p := "^" + t + "$"
		for i := 0; i+3 <= len(p); i++ {
			add("g:"+p[i:i+3], 0.2)
		}
	}
	var sum float64
	for _, x := range v {
		sum += x * x
	}
	if sum > 0 {
		for i := range v {
			v[i] /= math.Sqrt(sum)
		}
	}
	return v
}

// Cosine of two unit vectors is their dot product.
func Cosine(a, b Vector) (s float64) {
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// VectorIndex compares the query with every document (exact search). Large
// systems use an approximate index such as HNSW instead.
type VectorIndex struct {
	docs []corpus.Doc
	vecs []Vector
}

// NewVector embeds every document once.
func NewVector(docs []corpus.Doc) *VectorIndex {
	ix := &VectorIndex{docs: docs, vecs: make([]Vector, len(docs))}
	for i, d := range docs {
		ix.vecs[i] = Embed(d.Title + " " + d.Text)
	}
	return ix
}

// Search returns the k most similar documents. Unlike BM25 it always returns
// something, however unrelated, so callers need a score threshold.
func (ix *VectorIndex) Search(query string, k int) []Hit {
	q := Embed(query)
	hits := make([]Hit, len(ix.docs))
	for i, d := range ix.docs {
		hits[i] = Hit{d, Cosine(q, ix.vecs[i])}
	}
	return top(hits, k)
}
