package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"prototypes/25-game-leaderboard/internal/domain"
)

// A crash that cuts off only the final newline must not cost a later win.
func TestWinLedgerTornNewline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.jsonl")
	open := func() *FileWins {
		l, err := OpenWins(path)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	l := open()
	l.Record(domain.Win{MatchID: "m1", User: "a", Points: 1})
	l.Record(domain.Win{MatchID: "m2", User: "a", Points: 1})
	l.Close()
	info, _ := os.Stat(path)
	if err := os.Truncate(path, info.Size()-1); err != nil {
		t.Fatal(err)
	}
	l = open()
	l.Record(domain.Win{MatchID: "m3", User: "b", Points: 1})
	l.Close()
	l = open()
	defer l.Close()
	if got := l.All(); len(got) != 2 || got[0].MatchID != "m1" || got[1].MatchID != "m3" {
		t.Fatal(got)
	}
}

// One Range answer must describe one moment: ranks never decrease down the list
// and never exceed the position.
func TestRangeIsConsistentUnderWrites(t *testing.T) {
	s := NewSortedSet()
	for i := range 20 {
		s.IncrBy(fmt.Sprint(i), 1, int64(i))
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 100; ; i++ {
			select {
			case <-stop:
				return
			default:
				s.IncrBy(fmt.Sprint(i*7%20), int64(1+i%5), int64(i))
			}
		}
	}()
	defer func() { close(stop); wg.Wait() }()
	for range 50_000 {
		es := s.Range(1, 10)
		for i, e := range es {
			if e.Rank > e.Position || (i > 0 && (e.Rank < es[i-1].Rank || e.Score > es[i-1].Score)) {
				t.Fatalf("torn read: %+v", es)
			}
		}
	}
}
