package main

import (
	"slices"
	"testing"
)

func ids(api *API, limit int, onFirst func()) (out []int) {
	for t, err := range All(api, limit) {
		if err != nil {
			return append(out, -1)
		}
		out = append(out, t.ID)
		if len(out) == 1 && onFirst != nil {
			onFirst()
		}
	}
	return out
}

func TestStableUnderInserts(t *testing.T) {
	a := seed()
	got := ids(a, 3, func() { a.Add(1) })
	if !slices.Equal(got, []int{7, 6, 5, 4, 3, 2, 1}) {
		t.Fatal(got)
	}
}

func TestEdges(t *testing.T) {
	if got := ids(&API{}, 3, nil); len(got) != 0 {
		t.Fatal(got)
	}
	a := seed()
	if got := ids(a, 7, nil); len(got) != 7 || a.Calls != 1 {
		t.Fatal(got, a.Calls)
	}
	a = seed()
	a.FailNext = true
	if got := ids(a, 3, nil); !slices.Equal(got, []int{-1}) {
		t.Fatal(got)
	}
}

func TestEarlyBreakStopsFetching(t *testing.T) {
	a := seed()
	for range All(a, 2) {
		break
	}
	if a.Calls != 1 {
		t.Fatal(a.Calls)
	}
}
