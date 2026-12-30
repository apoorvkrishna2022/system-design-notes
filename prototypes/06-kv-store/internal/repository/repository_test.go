package repository

import (
	"slices"
	"testing"

	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/repository/lsm"
)

func TestImplementations(t *testing.T) {
	for _, store := range []Store{MemoryStore{}, NewDurableStore(t.TempDir(), lsm.Options{})} {
		r, err := store.Open("n1")
		if err != nil {
			t.Fatal(err)
		}
		v := []domain.Version{{Value: "x", Dot: domain.Dot{Node: "n1", N: 1}}}
		for range 2 { // merging twice changes nothing
			if err := r.Merge("k/with/slash", v); err != nil {
				t.Fatal(err)
			}
		}
		if err := r.MergeHint("n2", "a/b", v); err != nil {
			t.Fatal(err)
		}
		hints, _ := r.Hints()
		if len(hints) != 1 || hints[0].Target != "n2" || hints[0].Key != "a/b" {
			t.Fatal(hints)
		}
		a, _ := r.NextSequence(0)
		b, _ := r.NextSequence(10)
		if a != 1 || b != 11 {
			t.Fatal(a, b)
		}
		r.Close()
		r, err = store.Open("n1")
		if err != nil {
			t.Fatal(err)
		}
		got, _ := r.Load("k/with/slash")
		seq, _ := r.NextSequence(0)
		if store.Durable() {
			if !slices.Equal(domain.Values(got), []string{"x"}) || seq != 12 {
				t.Fatal("durable store lost data", got, seq)
			}
		} else if len(got) != 0 {
			t.Fatal("memory store should forget")
		}
		r.Close()
	}
}
