package service

import (
	"math"
	"testing"

	"prototypes/agent-patterns/evals/text-overlap/internal/domain"
)

func near(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestPapineniClipping(t *testing.T) {
	m, n := Clipped(Tokens("the the the the the the the"),
		[][]string{Tokens("The cat is on the mat."), Tokens("There is a cat on the mat.")}, 1)
	if m != 2 || n != 7 {
		t.Fatalf("got %d/%d, want 2/7", m, n)
	}
}

func TestBLEUByHand(t *testing.T) {
	// p1..p4 = 5/6, 3/5, 2/4, 1/3; product 1/12; equal lengths so BP = 1.
	b := BLEU([]domain.Segment{{Cand: "the cat sat on the mat", Refs: []string{"the cat sat on a mat"}}})
	near(t, "bleu", b.Score, math.Pow(1.0/12, 0.25))
	// all precisions 1, c=4 r=6
	b = BLEU([]domain.Segment{{Cand: "the cat sat on", Refs: []string{"the cat sat on a mat"}}})
	near(t, "short", b.Score, math.Exp(1-6.0/4))
}

func TestBLEUClosestReferenceAndCorpusPooling(t *testing.T) {
	b := BLEU([]domain.Segment{{Cand: "a b c d e", Refs: []string{"a b c d", "a b c d e f g h i"}}})
	if b.RefLen != 4 || b.BP != 1 {
		t.Fatalf("ref len %d bp %v", b.RefLen, b.BP)
	}
	// Pooled: a short segment with no 4-grams does not zero the corpus.
	p := BLEU([]domain.Segment{{Cand: "a b c d", Refs: []string{"a b c d"}}, {Cand: "e f", Refs: []string{"e f"}}})
	near(t, "pooled", p.Score, 1)
}

func TestRougeByHand(t *testing.T) {
	ref := "police killed the gunman"
	near(t, "S2 L", RougeL("police kill the gunman", ref).F, 0.75)
	near(t, "S3 L", RougeL("the gunman kill police", ref).F, 0.5)
	near(t, "S2 R2", RougeN("police kill the gunman", ref, 2).R, 1.0/3)
	near(t, "S3 R2", RougeN("the gunman kill police", ref, 2).R, 1.0/3)
}

func TestEmpty(t *testing.T) {
	if BLEU([]domain.Segment{{Cand: "", Refs: []string{"a"}}}).Score != 0 || RougeL("", "a").F != 0 || RougeN("a", "", 2).F != 0 {
		t.Fatal("empty input must score 0")
	}
}
