package service

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"

	"prototypes/21-ad-click-aggregation/internal/domain"
	"prototypes/21-ad-click-aggregation/internal/loadgen"
	"prototypes/21-ad-click-aggregation/internal/repository"
)

const start = int64(1_767_268_800_000)

var lenient = Config{WatermarkDelay: 10 * domain.Minute}

func setup(t *testing.T, hot map[string]int) (*Mapper, []domain.Click) {
	t.Helper()
	raw, err := repository.OpenFileRawStore(filepath.Join(t.TempDir(), "raw"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { raw.Close() })
	m := &Mapper{Log: repository.NewMemoryEventLog(4), Raw: raw, HotAds: hot}
	clicks := loadgen.Generate(loadgen.Options{Seed: 1, Clicks: 5000, Ads: 30, Start: start,
		Duration: 5 * domain.Minute, HotShare: 0.3, DupShare: 0.05, LateShare: 0.02})
	for _, c := range clicks {
		if err := m.Ingest(c); err != nil {
			t.Fatal(err)
		}
	}
	return m, clicks
}

func truth(clicks []domain.Click) map[string]int64 {
	seen, out := map[string]bool{}, map[string]int64{}
	for _, c := range clicks {
		if !seen[c.ID] {
			seen[c.ID] = true
			out[c.AdID]++
		}
	}
	return out
}

func check(t *testing.T, store repository.AggregateStore, want map[string]int64) (wrong int) {
	t.Helper()
	q := Query{store}
	for ad, n := range want {
		if q.Count(ad, "all", start, start+10*domain.Minute) != n {
			wrong++
		}
	}
	return wrong
}

// crashRun processes partition by partition, killing the node on one commit
// and replacing it.
func crashRun(t *testing.T, log repository.EventLog, store repository.AggregateStore, arm func()) {
	t.Helper()
	for p := range log.Partitions() {
		a, err := NewAggregator(p, log, store, lenient)
		if err != nil {
			t.Fatal(err)
		}
		for step := 0; ; step++ {
			if step == 2 {
				arm()
			}
			n, err := a.Step(200)
			if err == domain.ErrCrash {
				if a, err = NewAggregator(p, log, store, lenient); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			if n == 0 {
				break
			}
		}
		// No watermark flush in the middle: everything is closed at the end.
		if err := a.Flush(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestExactlyOnceNeedsAtomicCommit(t *testing.T) {
	m, clicks := setup(t, nil)
	want := truth(clicks)
	cfg := Config{WatermarkDelay: 0, AllowedLateness: 10 * domain.Minute}
	for name, tc := range map[string]struct {
		offsetFirst, split, exact bool
	}{"atomic": {exact: true}, "resultsFirst": {split: true}, "offsetFirst": {split: true, offsetFirst: true}} {
		path := filepath.Join(t.TempDir(), "commits")
		atomic, err := repository.OpenAtomicStore(path)
		if err != nil {
			t.Fatal(err)
		}
		defer atomic.Close()
		var store repository.AggregateStore = atomic
		arm := func() { atomic.CrashNext = true }
		if tc.split {
			s := repository.NewSplitStore(tc.offsetFirst)
			store, arm = s, func() { s.CrashNext = true }
		}
		saved := lenient
		lenient = cfg // emit results during the run, so a crash can hurt them
		crashRun(t, m.Log, store, arm)
		lenient = saved
		if wrong := check(t, store, want); (wrong == 0) != tc.exact {
			t.Errorf("%s: %d ads wrong", name, wrong)
		}
		if tc.exact {
			// Reopening replays the commit log to the same answer.
			again, err := repository.OpenAtomicStore(path)
			if err != nil || check(t, again, want) != 0 {
				t.Errorf("after reopen: %v", err)
			}
			again.Close()
		}
	}
}

func TestWatermarkLatenessAndReconciliation(t *testing.T) {
	m, clicks := setup(t, nil)
	strict := repository.NewSplitStore(false)
	s, err := Run(m.Log, strict, Config{}, 100)
	if err != nil || s.Dropped == 0 || s.Duplicates == 0 {
		t.Fatal(s, err)
	}
	diffs, err := Recalculate(m.Raw, strict)
	if err != nil || len(diffs) == 0 {
		t.Fatal(len(diffs), err)
	}
	if err := Repair(strict, diffs); err != nil {
		t.Fatal(err)
	}
	if diffs, _ = Recalculate(m.Raw, strict); len(diffs) != 0 {
		t.Fatal("still wrong after repair", len(diffs))
	}
	if check(t, strict, truth(clicks)) != 0 {
		t.Fatal("repaired counts differ from truth")
	}

	// With enough allowed lateness, corrections catch every straggler.
	patient := repository.NewSplitStore(false)
	s, err = Run(m.Log, patient, Config{AllowedLateness: math.MaxInt32}, 100)
	if err != nil || s.Dropped != 0 || s.Corrections == 0 || check(t, patient, truth(clicks)) != 0 {
		t.Fatal(s, err)
	}
}

func TestHotKeySplittingKeepsTotals(t *testing.T) {
	m, clicks := setup(t, map[string]int{"ad-000": 4})
	perPartition := 0
	for p := range 4 {
		for _, c := range m.Log.Read(p, 0, 1<<20) {
			if c.AdID == "ad-000" {
				perPartition++
				break
			}
		}
	}
	if perPartition != 4 {
		t.Fatal("hot ad not spread:", perPartition)
	}
	store := repository.NewSplitStore(false)
	if _, err := Run(m.Log, store, lenient, 100); err != nil {
		t.Fatal(err)
	}
	want := truth(clicks)
	if n := check(t, store, want); n != 0 {
		t.Fatal(n, "ads wrong")
	}
	top := Query{store}.TopAds(3, 5, "all", start+5*domain.Minute)
	if len(top) != 3 || top[0].AdID != "ad-000" || top[0].Count != want["ad-000"] {
		t.Fatal(top)
	}
}

func TestFiltersPartitionTheTotal(t *testing.T) {
	m, _ := setup(t, nil)
	store := repository.NewSplitStore(false)
	Run(m.Log, store, lenient, 100)
	q := Query{store}
	end := start + 5*domain.Minute
	all := q.Count("ad-001", "all", start, end)
	if all == 0 || all != q.Count("ad-001", "us", start, end)+q.Count("ad-001", "non_us", start, end) {
		t.Fatal(all)
	}
}

// A client with a wrong clock must not push the watermark into the future.
func TestFutureEventTimeDoesNotStallTheStream(t *testing.T) {
	raw, err := repository.OpenFileRawStore(filepath.Join(t.TempDir(), "raw"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	m := &Mapper{Log: repository.NewMemoryEventLog(1), Raw: raw}
	for i, at := range []int64{start + 365*24*60*domain.Minute, start} {
		c := domain.Click{ID: fmt.Sprint(i), AdID: "a", EventTime: at, IngestTime: start}
		if err := m.Ingest(c); err != nil {
			t.Fatal(err)
		}
	}
	store := repository.NewSplitStore(false)
	s, err := Run(m.Log, store, Config{}, 10)
	if err != nil || s.Dropped != 0 || (Query{store}).Count("a", "all", start, start+domain.Minute) != 1 {
		t.Fatalf("on-time click lost: %+v %v (invalid=%d)", s, err, m.Invalid)
	}
}
