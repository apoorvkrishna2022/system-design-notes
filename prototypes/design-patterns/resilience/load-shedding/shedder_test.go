package main

import "testing"

func TestPriorityHeadroom(t *testing.T) {
	s := NewShedder(10)
	var releases []func()
	admit := func(p Priority) bool {
		rel, ok := s.Admit(p)
		if ok {
			releases = append(releases, rel)
		}
		return ok
	}
	for range 5 {
		admit(Background)
	}
	if admit(Background) || !admit(Normal) {
		t.Fatal("background must be cut off at half capacity")
	}
	admit(Normal)
	admit(Normal)
	if admit(Normal) || !admit(Critical) || !admit(Critical) || admit(Critical) {
		t.Fatal("limits wrong")
	}
	releases[0]()
	releases[0]() // double release must be harmless
	if !admit(Critical) || admit(Critical) {
		t.Fatal("release should free exactly one slot")
	}
}

func TestSheddingKeepsGoodput(t *testing.T) {
	without, _ := simulate(nil)
	with, q := simulate(NewShedder(20))
	if sum(with.good) < 5*sum(without.good) || sum(with.wasted) != 0 || q > 20 {
		t.Fatalf("with=%d wasted=%d q=%d without=%d", sum(with.good), sum(with.wasted), q, sum(without.good))
	}
	if with.good[Critical] != with.offered[Critical] {
		t.Fatalf("critical lost requests: %d/%d", with.good[Critical], with.offered[Critical])
	}
}
