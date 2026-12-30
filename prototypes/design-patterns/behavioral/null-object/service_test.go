package main

import "testing"

func TestDefaultsAreSafeAndBehaveTheSame(t *testing.T) {
	db := map[string]string{"a": "u"}
	counts := Counter{}
	for _, s := range []*Service{New(db), New(db, WithCache(MapCache{}), WithMetrics(counts))} {
		for range 2 {
			if v, err := s.Lookup("a"); err != nil || v != "u" {
				t.Fatal(v, err)
			}
		}
		if _, err := s.Lookup("nope"); err == nil {
			t.Fatal("missing code must still error")
		}
	}
	if counts["hit"] != 1 || counts["miss"] != 2 {
		t.Fatal(counts)
	}
}
