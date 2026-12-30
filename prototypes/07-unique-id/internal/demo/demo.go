// Package demo is the narrated walk through the chapter.
package demo

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"prototypes/07-unique-id/internal/base62"
	"prototypes/07-unique-id/internal/btree"
	"prototypes/07-unique-id/internal/clock"
	"prototypes/07-unique-id/internal/domain"
	"prototypes/07-unique-id/internal/repository"
	"prototypes/07-unique-id/internal/service"
	"prototypes/07-unique-id/internal/uuid"
)

// collide runs next concurrently and counts repeated values.
func collide(goroutines, each int, next func() int64) (total, duplicates int) {
	out := make([][]int64, goroutines)
	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range each {
				out[g] = append(out[g], next())
			}
		}()
	}
	wg.Wait()
	all := slices.Concat(out...)
	slices.Sort(all)
	for i := 1; i < len(all); i++ {
		if all[i] == all[i-1] {
			duplicates++
		}
	}
	return len(all), duplicates
}

func must(id int64, err error) int64 {
	if err != nil {
		panic(err) // only used where the demo knows the call cannot fail
	}
	return id
}

// Run writes the demo to w.
func Run(w io.Writer) error {
	say := func(format string, args ...any) { fmt.Fprintf(w, format+"\n", args...) }
	dir, err := os.MkdirTemp("", "mintline")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	say("== 1. Multi-master auto_increment (step = number of masters) ==")
	a, b := service.NewAutoIncrement(1, 2), service.NewAutoIncrement(2, 2)
	var seen []string
	for _, m := range []*service.AutoIncrement{a, a, a, a, b, a, b} {
		seen = append(seen, strconv.FormatInt(m.Next(), 10))
	}
	say("in order of creation: %s   <- unique, but NOT ordered by time", strings.Join(seen, " "))
	// Add a third master: the step must change on the fly.
	used := map[int64]bool{}
	for _, s := range seen {
		n, _ := strconv.ParseInt(s, 10, 64)
		used[n] = true
	}
	c := service.NewAutoIncrement(3, 3)
	clashes := 0
	for range 5 {
		if used[c.Next()] {
			clashes++
		}
	}
	say("adding a third master (start 3, step 3): %d of its first 5 ids already exist\n", clashes)

	say("== 2. Ticket server ==")
	racy := &service.RacyCounter{}
	total, dups := collide(8, 500, racy.Next)
	say("counter read and written in two steps: %d ids, %d duplicates", total, dups)
	t1, err := service.NewTicketServer(repository.NewFileHighWater(filepath.Join(dir, "odd")), 1, 2)
	if err != nil {
		return err
	}
	t2, err := service.NewTicketServer(repository.NewFileHighWater(filepath.Join(dir, "even")), 2, 2)
	if err != nil {
		return err
	}
	seg := service.NewSegment(t1, 100)
	start := time.Now()
	total, dups = collide(8, 250, func() int64 { return must(seg.Next()) })
	say("atomic + blocks of 100:                %d ids, %d duplicates, only %d disk writes (%v)",
		total, dups, t1.Writes(), time.Since(start).Round(time.Millisecond))
	start = time.Now()
	for range 50 {
		must(t1.Reserve(1))
	}
	say("one durable write per id instead:      %v per id", (time.Since(start) / 50).Round(10*time.Microsecond))
	t1.SetDown(true)
	_, errSeg := service.NewSegment(t1, 100).Next()
	say("primary down (single point of failure): %v", errSeg)
	id, err := t2.Reserve(1)
	if err != nil {
		return err
	}
	say("fail over to the 'even' server:        got %d (unique, but smaller than earlier ids)", id)
	// The same service over two repositories: only one survives a restart.
	for _, r := range []struct {
		name string
		repo repository.HighWaterRepository
	}{{"in memory", repository.NewMemoryHighWater()}, {"on disk", repository.NewFileHighWater(filepath.Join(dir, "restart"))}} {
		before, err := service.NewTicketServer(r.repo, 1, 1)
		if err != nil {
			return err
		}
		issued := must(before.Reserve(1))
		if r.name == "in memory" {
			r.repo = repository.NewMemoryHighWater() // the process died
		}
		after, err := service.NewTicketServer(r.repo, 1, 1)
		if err != nil {
			return err
		}
		say("counter kept %-9s issued %d, after restart issued %d", r.name+":", issued, must(after.Reserve(1)))
	}
	say("")

	say("== 3. UUIDs: no coordination, 128 bits ==")
	v7 := uuid.NewV7(&clock.System{})
	say("v4: %s\nv4: %s   <- no order", uuid.NewV4(), uuid.NewV4())
	say("v7: %s\nv7: %s   <- time first, so they sort\n", v7.Next(), v7.Next())

	say("== 4. Snowflake: 64 bits, time-ordered, no coordination ==")
	wall := &clock.System{}
	reg := service.NewRegistry(repository.NewMemoryLeases(), wall, time.Minute)
	var gens []*service.Generator
	for i := range 4 {
		dc, machine, err := reg.Acquire("api-" + strconv.Itoa(i))
		if err != nil {
			return err
		}
		g, err := service.NewGenerator(dc, machine, wall, service.Wait, nil)
		if err != nil {
			return err
		}
		gens = append(gens, g)
	}
	first := must(gens[0].Next())
	p := domain.Decode(first)
	say("id %d = base62 %s -> time %s dc=%d machine=%d seq=%d", first, base62.Encode(first),
		p.Time.Format("15:04:05.000"), p.DC, p.Machine, p.Sequence)
	var turn sync.Mutex
	n := 0
	start = time.Now()
	total, dups = collide(16, 25_000, func() int64 {
		turn.Lock()
		n++
		g := gens[n%len(gens)]
		turn.Unlock()
		return must(g.Next())
	})
	el := time.Since(start)
	say("16 goroutines, 4 machines: %d ids, %d duplicates, %v (%.0f ids/s; requirement is 10,000/s)",
		total, dups, el.Round(time.Millisecond), float64(total)/el.Seconds())

	sim := clock.NewSim(domain.EpochMillis + 1_000_000)
	g, err := service.NewGenerator(1, 1, sim, service.Wait, nil)
	if err != nil {
		return err
	}
	for range 10_000 { // the clock is frozen, so only Sleep moves it
		must(g.Next())
	}
	say("10000 ids inside a frozen millisecond: sequence ran out %d times, generator waited for the next ms\n", g.SeqExhausted)

	say("== 5. Two servers configured with the same machine id ==")
	sim = clock.NewSim(domain.EpochMillis + 2_000_000)
	x, _ := service.NewGenerator(1, 7, sim, service.Wait, nil)
	y, _ := service.NewGenerator(1, 7, sim, service.Wait, nil)
	dups = 0
	for range 1000 {
		if must(x.Next()) == must(y.Next()) {
			dups++
		}
		sim.Advance(1)
	}
	say("same id twice: %d of 1000 pairs collide. Registry leases prevent this:", dups)
	sim = clock.NewSim(domain.EpochMillis)
	reg = service.NewRegistry(repository.NewMemoryLeases(), sim, 10*time.Second)
	dc1, m1, _ := reg.Acquire("server-A")
	_, m2, _ := reg.Acquire("server-B")
	sim.Advance(11_000)
	_, m3, _ := reg.Acquire("server-C")
	say("A got machine %d, B got %d; A stops heartbeating, C is given %d; A's renew now returns %v (it must stop)\n",
		m1, m2, m3, reg.Renew("server-A", dc1, m1))

	say("== 6. The clock jumps backwards (NTP correction) ==")
	for _, pol := range []service.RollbackPolicy{service.Naive, service.Refuse, service.Wait, service.Borrow} {
		sim := clock.NewSim(domain.EpochMillis + 5_000_000)
		g, err := service.NewGenerator(1, 1, sim, pol, nil)
		if err != nil {
			return err
		}
		ids := map[int64]bool{}
		dups, errs := 0, 0
		mint := func() {
			id, err := g.Next()
			switch {
			case err != nil:
				errs++
			case ids[id]:
				dups++
			default:
				ids[id] = true
			}
		}
		for range 100 {
			mint()
			sim.Advance(1)
		}
		sim.Advance(-50)
		before := sim.NowMillis()
		for range 40 {
			mint()
			sim.Advance(1)
		}
		say("policy %-7s after -50ms: %2d duplicates, %2d errors, %3d ms of extra waiting", pol, dups, errs, sim.NowMillis()-before-40)
	}
	// Restart with a clock that is behind.
	state := repository.NewFileHighWater(filepath.Join(dir, "hwm"))
	sim = clock.NewSim(domain.EpochMillis + 9_000_000)
	g1, err := service.NewGenerator(2, 2, sim, service.Refuse, state)
	if err != nil {
		return err
	}
	last := must(g1.Next())
	sim.Advance(-5000) // reboot: the clock is 5s behind
	g2, err := service.NewGenerator(2, 2, sim, service.Refuse, state)
	if err != nil {
		return err
	}
	_, errRestart := g2.Next()
	say("restart with clock 5s behind, state on disk: %v", errRestart)
	sim.Advance(7000)
	say("after the clock passes the saved mark: new id > old id is %v\n", must(g2.Next()) > last)

	say("== 7. Why sortable matters: 200k inserts into a B+tree primary key ==")
	say("%-20s %-11s %-10s %-12s %s", "key", "leaf pages", "page fill", "page splits", "buffer-pool misses")
	sf, _ := service.NewGenerator(1, 1, &clock.System{}, service.Wait, nil)
	v7 = uuid.NewV7(&clock.System{})
	for _, k := range []struct {
		name string
		next func() []byte
	}{
		{"UUIDv4 (random)", func() []byte { u := uuid.NewV4(); return u[:] }},
		{"UUIDv7", func() []byte { u := v7.Next(); return u[:] }},
		{"Snowflake (8 bytes)", func() []byte { return binary.BigEndian.AppendUint64(nil, uint64(must(sf.Next()))) }},
	} {
		tree := btree.New(100, 64)
		for range 200_000 {
			tree.Insert(k.next())
		}
		s := tree.Stats()
		say("%-20s %-11d %8.0f%% %-2s %-12d %d", k.name, s.LeafPages, s.FillPct, "", s.Splits, s.Misses)
	}
	say("Pages hold 100 keys here for every key type; in a real database 8-byte keys also fit more per page.")
	return nil
}
