package main

import (
	"context"
	"io"
	"strings"
	"testing"
)

func TestGraphRAG(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if r.Triples != 8 || r.Dropped != 1 {
		t.Errorf("extraction: %+v", r)
	}
	if strings.Contains(r.Baseline, "[g2]") {
		t.Errorf("baseline should miss the middle hop: %q", r.Baseline)
	}
	if !strings.HasPrefix(r.Local, "Pune") {
		t.Errorf("local: %q", r.Local)
	}
	if r.Communities < 2 || !strings.Contains(r.Global, "AquaMop") || !strings.Contains(r.Global, "DustyMini") {
		t.Errorf("global: %+v", r)
	}
}

func TestCommunitiesDoNotMixIslands(t *testing.T) {
	g := newMemoryGraph()
	g.Add(Triple{Subject: "a", Object: "b"})
	g.Add(Triple{Subject: "c", Object: "d"})
	if got := communities(g); len(got) != 2 {
		t.Fatal(got)
	}
}
