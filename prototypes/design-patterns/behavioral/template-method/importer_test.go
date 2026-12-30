package main

import "testing"

func TestSkeletonRulesApplyToEveryFormat(t *testing.T) {
	l := &Ledger{}
	if r, err := Import(l, CSVBank{}, csvFile); err != nil || r != (Report{2, 1, 0}) {
		t.Fatal(r, err)
	}
	if r, err := Import(l, JSONBank{}, jsonFile); err != nil || r != (Report{1, 0, 2}) {
		t.Fatal(r, err)
	}
	if r, err := Import(l, JSONBank{}, jsonFile); err != nil || r != (Report{0, 1, 2}) {
		t.Fatal(r, err)
	}
	if l.Total != 1500 {
		t.Fatal(l.Total)
	}
}

func TestParseErrorWritesNothing(t *testing.T) {
	for _, f := range []Format{CSVBank{}, JSONBank{}} {
		l := &Ledger{}
		if _, err := Import(l, f, "a,notanumber"); err == nil || l.Total != 0 {
			t.Fatal(f.Name(), err)
		}
	}
}

func TestEmbeddingDoesNotOverride(t *testing.T) {
	if got := (salesReport{}).Render(); got != "== generic report ==" {
		t.Fatal(got)
	}
}
