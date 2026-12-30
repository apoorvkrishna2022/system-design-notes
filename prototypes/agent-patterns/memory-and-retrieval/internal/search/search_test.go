package search

import (
	"testing"

	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
)

func TestIndexes(t *testing.T) {
	docs := corpus.Handbook().All()
	if got := NewBM25(docs).Search("what is ERR-4012", 1); got[0].Doc.ID != "kb-err4012" {
		t.Fatalf("bm25: %v", IDs(got))
	}
	// No shared word with the refund page: only the concept table links them.
	const q = "reimbursement timing"
	if got := NewBM25(docs).Search(q, 1); len(got) != 0 {
		t.Fatalf("bm25 should miss: %v", IDs(got))
	}
	if got := NewVector(docs).Search(q, 1); got[0].Doc.ID != "kb-refund" {
		t.Fatalf("vector: %v", IDs(got))
	}
	if n := len(NewBM25(nil).Search("x", 3)) + len(NewVector(docs).Search("x", -1)); n != 0 {
		t.Fatal("edge cases")
	}
}

func TestRRFPrefersAgreement(t *testing.T) {
	d := func(id string) Hit { return Hit{Doc: corpus.Doc{ID: id}} }
	got := RRF(3, []Hit{d("a"), d("b")}, []Hit{d("c"), d("b")})
	if got[0].Doc.ID != "b" {
		t.Fatalf("%v", IDs(got))
	}
}
