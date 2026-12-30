package service

import (
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"prototypes/07-unique-id/internal/clock"
	"prototypes/07-unique-id/internal/domain"
	"prototypes/07-unique-id/internal/repository"
)

const start = domain.EpochMillis

func newGen(t *testing.T, c clock.Clock, p RollbackPolicy, s repository.HighWaterRepository) *Generator {
	t.Helper()
	g, err := NewGenerator(3, 4, c, p, s)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func next(t *testing.T, f func() (int64, error)) int64 {
	id, err := f()
	if err != nil {
		t.Error(err)
	}
	return id
}

func assertUnique(t *testing.T, goroutines, each int, f func() (int64, error)) {
	t.Helper()
	out := make([][]int64, goroutines)
	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range each {
				out[g] = append(out[g], next(t, f))
			}
		}()
	}
	wg.Wait()
	all := slices.Concat(out...)
	slices.Sort(all)
	if n := len(slices.Compact(all)); n != goroutines*each {
		t.Fatalf("only %d unique of %d", n, goroutines*each)
	}
}

func TestUniqueUnderConcurrency(t *testing.T) {
	assertUnique(t, 32, 2000, newGen(t, &clock.System{}, Wait, nil).Next)
}

func TestIncreasingAndDecodable(t *testing.T) {
	sim := clock.NewSim(start + 1234)
	g := newGen(t, sim, Wait, nil)
	prev := int64(-1)
	for range 10_000 { // forces sequence exhaustion
		id := next(t, g.Next)
		if id <= prev {
			t.Fatal("not increasing")
		}
		prev = id
	}
	p := domain.Decode(prev)
	if p.DC != 3 || p.Machine != 4 || p.Time.UnixMilli() != sim.NowMillis() || g.SeqExhausted != 2 {
		t.Fatalf("%+v exhausted=%d", p, g.SeqExhausted)
	}
}

func TestRollbackPolicies(t *testing.T) {
	for _, pol := range []RollbackPolicy{Refuse, Wait, Borrow} {
		sim := clock.NewSim(start + 10_000)
		g := newGen(t, sim, pol, nil)
		last := next(t, g.Next)
		sim.Advance(-20)
		id, err := g.Next()
		if pol == Refuse {
			if !errors.Is(err, domain.ErrClockBackwards) {
				t.Fatalf("refuse: %v", err)
			}
		} else if err != nil || id <= last {
			t.Fatalf("%v: %d %v", pol, id, err)
		}
		sim.Advance(-10_000)
		if _, err := g.Next(); !errors.Is(err, domain.ErrClockBackwards) {
			t.Fatalf("%v must reject a huge rollback, got %v", pol, err)
		}
	}
	sim := clock.NewSim(start + 10_000)
	g := newGen(t, sim, Naive, nil)
	a := next(t, g.Next)
	sim.Advance(1)
	next(t, g.Next)
	sim.Advance(-1)
	if b := next(t, g.Next); a != b {
		t.Fatal("naive policy should reproduce the duplicate")
	}
}

func TestRestartNeverRepeats(t *testing.T) {
	state := repository.NewFileHighWater(filepath.Join(t.TempDir(), "hwm"))
	sim := clock.NewSim(start + 100_000)
	last := next(t, newGen(t, sim, Wait, state).Next)
	id := next(t, newGen(t, sim, Wait, state).Next) // same clock: must wait past the mark
	if id <= last || sim.NowMillis() <= start+100_000+reserveAhead {
		t.Fatalf("id %d last %d now %d", id, last, sim.NowMillis())
	}
}

func TestLimits(t *testing.T) {
	if _, err := NewGenerator(32, 0, clock.NewSim(0), Wait, nil); err == nil {
		t.Fatal("dc out of range accepted")
	}
	if _, err := newGen(t, clock.NewSim(start-1), Wait, nil).Next(); err == nil {
		t.Fatal("time before epoch accepted")
	}
	if _, err := newGen(t, clock.NewSim(start+domain.MaxTime+1), Wait, nil).Next(); err == nil {
		t.Fatal("41-bit overflow accepted")
	}
}

func TestRegistry(t *testing.T) {
	sim := clock.NewSim(0)
	r := NewRegistry(repository.NewMemoryLeases(), sim, time.Second)
	ids := map[[2]int]bool{}
	for i := range 1024 {
		dc, m, err := r.Acquire("n" + strconv.Itoa(i))
		if err != nil || ids[[2]int{dc, m}] {
			t.Fatal("duplicate or error", err)
		}
		ids[[2]int{dc, m}] = true
	}
	if _, _, err := r.Acquire("extra"); err == nil {
		t.Fatal("expected exhaustion")
	}
	sim.Advance(2000)
	dc, m, err := r.Acquire("extra")
	if err != nil || !r.Renew("extra", dc, m) || r.Renew("n0", 0, 0) {
		t.Fatal("expiry handling wrong", err)
	}
}

func TestTicketServer(t *testing.T) {
	repo := repository.NewFileHighWater(filepath.Join(t.TempDir(), "t"))
	s, err := NewTicketServer(repo, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	assertUnique(t, 10, 200, NewSegment(s, 50).Next)
	if s.Writes() != 40 {
		t.Fatal("writes", s.Writes())
	}
	restarted, err := NewTicketServer(repo, 1, 1)
	if err != nil || next(t, func() (int64, error) { return restarted.Reserve(1) }) != 2001 {
		t.Fatal("counter must survive restart", err)
	}
	restarted.SetDown(true)
	if _, err := restarted.Reserve(1); !errors.Is(err, domain.ErrServerDown) {
		t.Fatal(err)
	}
}
