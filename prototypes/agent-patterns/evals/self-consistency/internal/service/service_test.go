package service

import "testing"

func TestTally(t *testing.T) {
	v := Tally([]string{"Answer: 7.", "so Answer: 7", "Answer: 8", "no idea"})
	if v.Answer != "7" || v.Agreement != 0.5 {
		t.Fatalf("%+v", v)
	}
	if _, ok := Accept(v, 0.6); ok {
		t.Fatal("below threshold must abstain")
	}
}

func TestTieHasNoWinner(t *testing.T) {
	v := Tally([]string{"Answer: a", "Answer: b"})
	if v.Answer != "" || v.Agreement != 0 {
		t.Fatalf("%+v", v)
	}
	if v := Tally(nil); v.Agreement != 0 {
		t.Fatalf("%+v", v)
	}
}

func TestExtractUsesLastMarker(t *testing.T) {
	if a, ok := Extract("Answer: 1 ... wait. Answer: 2"); !ok || a != "2" {
		t.Fatal(a, ok)
	}
	if _, ok := Extract("Answer:  "); ok {
		t.Fatal("empty answer accepted")
	}
}
