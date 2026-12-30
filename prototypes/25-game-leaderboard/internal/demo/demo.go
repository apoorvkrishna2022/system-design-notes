// Package demo narrates the chapter.
package demo

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"prototypes/25-game-leaderboard/internal/domain"
	"prototypes/25-game-leaderboard/internal/repository"
	"prototypes/25-game-leaderboard/internal/service"
)

func section(w io.Writer, s string) { fmt.Fprintf(w, "\n=== %s ===\n", s) }

// Secret is shared by the demo "game server" and the service.
const Secret = "demo-only-secret"

// Month is the tournament used by the demo and server.
const Month = "2027-01"

func line(es []domain.Entry) string {
	var p []string
	for _, e := range es {
		p = append(p, fmt.Sprintf("#%d %s(%d)", e.Rank, e.User, e.Score))
	}
	return strings.Join(p, "  ")
}

// Load fills a board with n players whose scores are skewed: most play little.
func Load(b repository.Leaderboard, n int) {
	r := rand.New(rand.NewPCG(1, 1))
	for i := range n {
		b.Set(fmt.Sprintf("u%d", i), int64(min(r.ExpFloat64()*200, 999)), int64(i))
	}
}

func timed(f func()) time.Duration {
	start := time.Now()
	f()
	return time.Since(start)
}

// Run executes every scenario with up to n players.
func Run(w io.Writer, n int) error {
	dir, err := os.MkdirTemp("", "podium")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := api(w, filepath.Join(dir, "wins.jsonl")); err != nil {
		return err
	}
	naiveVsSortedSet(w, n)
	lostUpdates(w)
	sharding(w, n)
	failover(w)
	return nil
}

func api(w io.Writer, path string) error {
	section(w, "1. Only game servers may add points, and each match counts once")
	wins, err := repository.OpenWins(path)
	if err != nil {
		return err
	}
	board := func() repository.Leaderboard { return repository.NewSortedSet() }
	svc := service.New(wins, repository.GeneratedUsers{}, board, []byte(Secret))
	win := func(match, user string, pts int64) (int64, bool, error) {
		x := domain.Win{MatchID: match, User: user, Points: pts, Month: Month}
		return svc.Submit(x, service.Sign([]byte(Secret), x))
	}
	for i, u := range []string{"mary", "raj", "lee", "mary", "raj", "mary", "kim", "lee"} {
		if _, _, err := win(fmt.Sprintf("m%d", i), u, 1); err != nil {
			return err
		}
	}
	_, _, err = svc.Submit(domain.Win{MatchID: "x", User: "cheater", Points: 100, Month: Month}, "made-up")
	fmt.Fprintf(w, "  player posts own score: rejected? %v (%v)\n", errors.Is(err, domain.ErrBadSignature), err)
	score, dup, _ := win("m0", "mary", 1)
	fmt.Fprintf(w, "  match m0 redelivered: duplicate=%v, mary still has %d\n", dup, score)
	fmt.Fprintf(w, "  top: %s\n", line(svc.Top(Month, 10)))
	around, err := svc.Around(Month, "lee", 1)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "  around lee: %s\n", line(around))
	fmt.Fprintln(w, "  equal scores share a rank; whoever reached the score first is listed first")

	section(w, "2. The leaderboard store is wiped: rebuild it from the wins table")
	wins.Close()
	wins, err = repository.OpenWins(path) // a new process reads the file
	if err != nil {
		return err
	}
	defer wins.Close()
	svc = service.New(wins, repository.GeneratedUsers{}, board, []byte(Secret))
	fmt.Fprintf(w, "  empty after restart: %d entries\n", len(svc.Top(Month, 10)))
	fmt.Fprintf(w, "  replayed %d wins -> top: %s\n", svc.Rebuild(), line(svc.Top(Month, 10)))
	return nil
}

func naiveVsSortedSet(w io.Writer, n int) {
	section(w, "3. Relational-style scan vs sorted set (skip list)")
	fmt.Fprintf(w, "  %9s | %12s %12s | %12s %12s %6s\n", "players", "scan top10", "scan rank", "zset top10", "zset rank", "hops")
	for _, size := range []int{n / 100, n / 10, n} {
		naive, zset := repository.NewNaiveTable(), repository.NewSortedSet()
		Load(naive, size)
		Load(zset, size)
		u := fmt.Sprintf("u%d", size/2)
		var a, b domain.Entry
		nt := timed(func() { naive.Range(1, 10) })
		nr := timed(func() { a, _ = naive.Rank(u) })
		zt := timed(func() { zset.Range(1, 10) })
		zr := timed(func() { b, _ = zset.Rank(u) })
		fmt.Fprintf(w, "  %9d | %12v %12v | %12v %12v %6d   same answer: %v\n", size, nt.Round(time.Microsecond),
			nr.Round(time.Microsecond), zt.Round(time.Microsecond), zr.Round(time.Microsecond), zset.Hops(u), a == b)
	}
}

func lostUpdates(w io.Writer) {
	section(w, "4. Read-then-write loses points; an atomic increment does not")
	run := func(update func(b *repository.SortedSet, together *sync.WaitGroup)) int64 {
		b := repository.NewSortedSet()
		var done, together sync.WaitGroup
		together.Add(100)
		for range 100 {
			done.Add(1)
			go func() {
				defer done.Done()
				update(b, &together)
			}()
		}
		done.Wait()
		s, _ := b.Score("mary")
		return s
	}
	bad := run(func(b *repository.SortedSet, together *sync.WaitGroup) {
		old, _ := b.Score("mary")
		together.Done()
		together.Wait() // all 100 have read before any of them writes
		b.Set("mary", old+1, 1)
	})
	good := run(func(b *repository.SortedSet, together *sync.WaitGroup) {
		together.Done()
		together.Wait()
		b.IncrBy("mary", 1, 1)
	})
	fmt.Fprintf(w, "  100 concurrent wins, SELECT then UPDATE: score %d\n", bad)
	fmt.Fprintf(w, "  100 concurrent wins, ZINCRBY:            score %d\n", good)
}

func sharding(w io.Writer, n int) {
	section(w, "5. Sharding: range partitions vs hash partitions with scatter-gather")
	single := repository.NewSortedSet()
	ranged := repository.NewRangeSharded(10, 100)
	Load(single, n)
	Load(ranged, n)
	u := fmt.Sprintf("u%d", n/2)
	want, _ := single.Rank(u)
	got, _ := ranged.Rank(u)
	fmt.Fprintf(w, "  %d players. Range partitions by score (0-99, 100-199, ...):\n", n)
	fmt.Fprintf(w, "    players per shard %v  <- skewed scores make hot shards\n", ranged.Sizes())
	fmt.Fprintf(w, "    rank of %s: %d (single set says %d)\n", u, got.Rank, want.Rank)
	before := ranged.Moves
	for i := range 2000 {
		ranged.IncrBy(fmt.Sprintf("u%d", i), 25, int64(n+i))
	}
	fmt.Fprintf(w, "    2000 wins of 25 points moved %d players between shards\n", ranged.Moves-before)

	fmt.Fprintf(w, "  Hash partitions (CRC16 slots):\n")
	fmt.Fprintf(w, "    %6s | %17s %17s | %17s\n", "shards", "top10: entries", "page at 10000:", "rank: shard calls")
	for _, shards := range []int{2, 8, 32} {
		h := repository.NewHashSharded(shards)
		Load(h, n)
		h.Range(1, 10)
		top := h.Transferred.Swap(0)
		h.Range(10_000, 10)
		deep := h.Transferred.Load()
		h.Calls.Store(0)
		e, _ := h.Rank(u)
		fmt.Fprintf(w, "    %6d | %17d %17d | %17d   (rank %d)\n", shards, top, deep, h.Calls.Load(), e.Rank)
	}

	// Tail latency: a scatter-gather is as slow as its slowest shard. The
	// latencies below are a model, not a measurement.
	fmt.Fprintln(w, "  simulated: each shard answers in 1 ms, but 1% of answers take 20 ms")
	r := rand.New(rand.NewPCG(3, 3))
	for _, shards := range []int{1, 8, 32, 128} {
		slow := 0
		const queries = 20000
		for range queries {
			if slices.ContainsFunc(make([]struct{}, shards), func(struct{}) bool { return r.IntN(100) == 0 }) {
				slow++
			}
		}
		fmt.Fprintf(w, "    %4d shards: %5.1f%% of queries take 20 ms\n", shards, 100*float64(slow)/queries)
	}
}

func failover(w io.Writer) {
	section(w, "6. Primary dies before the replica caught up")
	r := repository.NewReplicated()
	for i := range 1000 {
		r.IncrBy(fmt.Sprintf("u%d", i%100), 1, int64(i))
		if i == 899 {
			r.Replicate()
		}
	}
	before, _ := r.Score("u99")
	lost := r.Failover()
	after, _ := r.Score("u99")
	fmt.Fprintf(w, "  promoted replica is missing %d writes: u99 had %d, now %d\n", lost, before, after)
	fmt.Fprintln(w, "  which is why the wins table, not the cache, is the source of truth (section 2)")
}
