package repository

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"prototypes/25-game-leaderboard/internal/domain"
)

// Every implementation must give identical answers.
func TestImplementationsAgree(t *testing.T) {
	ref := NewNaiveTable()
	others := map[string]Leaderboard{
		"sortedset": NewSortedSet(), "range": NewRangeSharded(5, 20), "hash": NewHashSharded(7), "replicated": NewReplicated(),
	}
	r := rand.New(rand.NewPCG(2, 2))
	for i := range 3000 {
		u, pts := fmt.Sprint(r.IntN(300)), int64(1+r.IntN(9))
		ref.IncrBy(u, pts, int64(i))
		for _, b := range others {
			b.IncrBy(u, pts, int64(i))
		}
	}
	for name, b := range others {
		if b.Len() != ref.Len() {
			t.Fatal(name, "len")
		}
		for _, from := range []int{1, 7, 150, ref.Len() - 3, ref.Len() + 5} {
			if got, want := b.Range(from, 10), ref.Range(from, 10); !slices.Equal(got, want) {
				t.Fatal(name, "range", from, got, want)
			}
		}
		for i := range 300 {
			got, ok := b.Rank(fmt.Sprint(i))
			want, wantOK := ref.Rank(fmt.Sprint(i))
			if got != want || ok != wantOK {
				t.Fatal(name, "rank", i, got, want)
			}
		}
	}
}

func TestConcurrentIncrementsAcrossShards(t *testing.T) {
	for _, b := range []Leaderboard{NewSortedSet(), NewRangeSharded(4, 10), NewHashSharded(4), NewReplicated()} {
		var wg sync.WaitGroup
		for g := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range 200 {
					b.IncrBy(fmt.Sprint(i%10), 1, int64(g*1000+i))
					b.Range(1, 3)
					b.Rank("1")
				}
			}()
		}
		wg.Wait()
		total := int64(0)
		for _, e := range b.Range(1, 100) {
			total += e.Score
		}
		if total != 1600 || b.Len() != 10 {
			t.Fatal(total, b.Len())
		}
	}
}

func TestWinLedgerIdempotentAndSurvivesTornWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.jsonl")
	l, err := OpenWins(path)
	if err != nil {
		t.Fatal(err)
	}
	w := domain.Win{MatchID: "m1", User: "a", Points: 1}
	l.Record(w)
	if _, fresh, _ := l.Record(w); fresh {
		t.Fatal("duplicate accepted")
	}
	l.Close()
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"match_id":"m2","us`) // crash in the middle of a write
	f.Close()
	l, err = OpenWins(path)
	if err != nil {
		t.Fatal(err)
	}
	l.Record(domain.Win{MatchID: "m3", User: "b", Points: 1})
	l.Close()
	l, _ = OpenWins(path)
	defer l.Close()
	if got := l.All(); len(got) != 2 || got[1].MatchID != "m3" {
		t.Fatal(got)
	}
}
