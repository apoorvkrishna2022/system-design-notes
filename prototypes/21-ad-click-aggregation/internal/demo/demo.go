// Package demo tells the story of chapter 21 with a running pipeline.
package demo

import (
	"fmt"
	"io"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"prototypes/21-ad-click-aggregation/internal/domain"
	"prototypes/21-ad-click-aggregation/internal/loadgen"
	"prototypes/21-ad-click-aggregation/internal/repository"
	"prototypes/21-ad-click-aggregation/internal/service"
	"prototypes/21-ad-click-aggregation/internal/topk"
	"prototypes/21-ad-click-aggregation/internal/window"
)

var start = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).UnixMilli()

const minutes = 6

type out struct {
	w      io.Writer
	dir    string
	clicks []domain.Click
}

func (o *out) say(format string, args ...any) { fmt.Fprintf(o.w, "  "+format+"\n", args...) }
func (o *out) title(s string)                 { fmt.Fprintf(o.w, "\n=== %s ===\n", s) }

func clock(t int64) string { return time.UnixMilli(t).UTC().Format("15:04:05") }

// pipeline maps the clicks into a fresh input log.
func (o *out) pipeline(name string, partitions int, hot map[string]int) (*service.Mapper, func(), error) {
	raw, err := repository.OpenFileRawStore(filepath.Join(o.dir, name+".raw"))
	if err != nil {
		return nil, nil, err
	}
	m := &service.Mapper{Log: repository.NewMemoryEventLog(partitions), Raw: raw, HotAds: hot}
	for _, c := range o.clicks {
		if err := m.Ingest(c); err != nil {
			raw.Close()
			return nil, nil, err
		}
	}
	return m, func() { raw.Close() }, nil
}

// truth counts unique clicks per ad, the number a perfect system reports.
func (o *out) truth() map[string]int64 {
	seen, m := map[string]bool{}, map[string]int64{}
	for _, c := range o.clicks {
		if !seen[c.ID] {
			seen[c.ID] = true
			m[c.AdID]++
		}
	}
	return m
}

// billingError compares what each advertiser would be billed with the truth.
func (o *out) billingError(store repository.AggregateStore) (wrongAds int, over, under int64) {
	q := service.Query{Store: store}
	for ad, n := range o.truth() {
		d := q.Count(ad, "all", start, start+minutes*domain.Minute) - n
		if d != 0 {
			wrongAds++
		}
		over += max(d, 0)
		under += max(-d, 0)
	}
	return wrongAds, over, under
}

// Run plays every scenario, using dir for files.
func Run(w io.Writer, dir string) error {
	o := &out{w: w, dir: dir, clicks: loadgen.Generate(loadgen.Options{Seed: 42, Clicks: 20000, Ads: 200,
		Start: start, Duration: minutes * domain.Minute, HotShare: 0.3, DupShare: 0.02, LateShare: 0.01})}
	for _, step := range []func(*out) error{basics, timeAndWindows, watermarks, exactlyOnce, hotKey, reconcile} {
		if err := step(o); err != nil {
			return err
		}
	}
	return nil
}

func basics(o *out) error {
	o.title("1. Map -> aggregate -> reduce")
	m, done, err := o.pipeline("basic", 3, nil)
	if err != nil {
		return err
	}
	defer done()
	store := repository.NewSplitStore(false)
	stats, err := service.Run(m.Log, store, service.Config{WatermarkDelay: 10 * domain.Minute}, 1000)
	if err != nil {
		return err
	}
	o.say("%d events in, %d duplicates removed, 3 partitions aggregated in parallel", stats.Processed, stats.Duplicates)
	q := service.Query{Store: store}
	end := start + minutes*domain.Minute
	o.say("top 3 ads, sliding window of the last 5 minutes: %v", q.TopAds(3, 5, "all", end))
	o.say("ad-001 in that window: all=%d us=%d non_us=%d (pre-aggregated filters)",
		q.Count("ad-001", "all", end-5*domain.Minute, end), q.Count("ad-001", "us", end-5*domain.Minute, end),
		q.Count("ad-001", "non_us", end-5*domain.Minute, end))
	return nil
}

func timeAndWindows(o *out) error {
	o.title("2. Event time vs processing time, and window types")
	truth, processing := map[int64]int{}, map[int64]int{}
	seen := map[string]bool{}
	for _, c := range o.clicks {
		if c.AdID == "ad-000" && !seen[c.ID] {
			seen[c.ID] = true
			truth[window.Tumbling(c.EventTime, domain.Minute)]++
			processing[window.Tumbling(c.IngestTime, domain.Minute)]++
		}
	}
	for _, m := range slices.Sorted(maps.Keys(processing)) {
		o.say("minute %s  by event time: %4d   by processing time: %4d  (%+d)", clock(m)[:5], truth[m], processing[m], processing[m]-truth[m])
	}
	o.say("Processing time moves late clicks into the wrong minute, even past the end of traffic.")

	ts := []int64{5, 12, 70, 75, 200} // seconds
	var hop []string
	for _, s := range window.Hopping(70, 60, 20) {
		hop = append(hop, fmt.Sprintf("[%d,%d)", s, s+60))
	}
	o.say("events at t=%v s:", ts)
	o.say("  tumbling 60s: t=70 is in [%d,%d)", window.Tumbling(70, 60), window.Tumbling(70, 60)+60)
	o.say("  hopping 60s every 20s: t=70 is in %s", strings.Join(hop, " "))
	o.say("  sliding 180s ending at t=240 sums the minute buckets %v", window.Sliding(240, 180, 60))
	o.say("  session with 30s gap: %v", window.Session(ts, 30))
	return nil
}

func watermarks(o *out) error {
	o.title("3. Watermark: completeness vs latency")
	m, done, err := o.pipeline("wm", 3, nil)
	if err != nil {
		return err
	}
	defer done()
	for _, c := range []service.Config{
		{WatermarkDelay: 0}, {WatermarkDelay: 5 * domain.Second}, {WatermarkDelay: 30 * domain.Second},
		{WatermarkDelay: 5 * domain.Second, AllowedLateness: 10 * domain.Minute},
	} {
		store := repository.NewSplitStore(false)
		s, err := service.Run(m.Log, store, c, 500)
		if err != nil {
			return err
		}
		_, _, off := o.billingError(store)
		o.say("delay=%-3v lateness=%-4v dropped=%-5d corrections=%-4d clicks missing=%-5d results %.1fs after window end",
			time.Duration(c.WatermarkDelay)*time.Millisecond, shortDuration(c.AllowedLateness), s.Dropped, s.Corrections, off,
			float64(s.EmitDelay)/float64(max(s.Windows, 1))/1000)
	}
	return nil
}

func shortDuration(ms int64) string {
	if ms == 0 {
		return "0s"
	}
	return fmt.Sprintf("%dm", ms/domain.Minute)
}

func exactlyOnce(o *out) error {
	o.title("4. Crash during commit: exactly-once needs one atomic write")
	m, done, err := o.pipeline("eo", 1, nil)
	if err != nil {
		return err
	}
	defer done()
	cfg := service.Config{WatermarkDelay: 5 * domain.Second, AllowedLateness: 10 * domain.Minute}
	atomicStore, err := repository.OpenAtomicStore(filepath.Join(o.dir, "commits"))
	if err != nil {
		return err
	}
	defer atomicStore.Close()
	resultsFirst, offsetFirst := repository.NewSplitStore(false), repository.NewSplitStore(true)
	for _, tc := range []struct {
		name  string
		store repository.AggregateStore
		crash func()
	}{
		{"results, then offset", resultsFirst, func() { resultsFirst.CrashNext = true }},
		{"offset, then results", offsetFirst, func() { offsetFirst.CrashNext = true }},
		{"one atomic record", atomicStore, func() { atomicStore.CrashNext = true }},
	} {
		node, err := service.NewAggregator(0, m.Log, tc.store, cfg)
		if err != nil {
			return err
		}
		crashedAt := 0
		for step := 1; ; step++ {
			if step == 4 {
				tc.crash()
			}
			n, err := node.Step(2000)
			if err == domain.ErrCrash {
				crashedAt = step
				// A new node takes over from the last checkpoint.
				if node, err = service.NewAggregator(0, m.Log, tc.store, cfg); err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return err
			}
			if n == 0 {
				break
			}
		}
		if err := node.Flush(); err != nil {
			return err
		}
		ads, over, under := o.billingError(tc.store)
		o.say("%-21s crash in batch %d -> %3d ads billed wrongly: %4d clicks over, %4d under", tc.name, crashedAt, ads, over, under)
	}
	return nil
}

func hotKey(o *out) error {
	o.title("5. Hot key: split, aggregate locally, merge globally")
	for _, split := range []int{1, 4} {
		m, done, err := o.pipeline(fmt.Sprintf("hot%d", split), 4, map[string]int{"ad-000": split})
		if err != nil {
			return err
		}
		var load []int
		var local [][]domain.AdCount
		for p := range 4 {
			events := m.Log.Read(p, 0, math.MaxInt32)
			load = append(load, len(events))
			// What this node alone would report as its top 3.
			counts := map[string]int64{}
			for _, c := range events {
				counts[c.AdID]++
			}
			h := topk.New(3)
			for ad, n := range counts {
				h.Offer(domain.AdCount{AdID: ad, Count: n})
			}
			local = append(local, h.Sorted())
		}
		store := repository.NewSplitStore(false)
		_, err = service.Run(m.Log, store, service.Config{WatermarkDelay: 10 * domain.Minute}, 1000)
		done()
		if err != nil {
			return err
		}
		o.say("split=%d events per node %v, busiest does %.1fx the average", split, load,
			float64(slices.Max(load))*4/float64(len(o.clicks)))
		if split > 1 {
			o.say("naive merge of per-node top 3 : %v", service.Merge(3, local...))
			q := service.Query{Store: store}
			o.say("sum per ad first, then top 3  : %v", q.TopAds(3, minutes, "all", start+minutes*domain.Minute))
		}
	}
	o.say("(the naive list is also inflated by duplicates, which only the aggregators remove)")
	return nil
}

func reconcile(o *out) error {
	o.title("6. End-of-day reconciliation against raw data")
	m, done, err := o.pipeline("recon", 3, nil)
	if err != nil {
		return err
	}
	defer done()
	store := repository.NewSplitStore(false)
	s, err := service.Run(m.Log, store, service.Config{WatermarkDelay: 5 * domain.Second}, 500)
	if err != nil {
		return err
	}
	diffs, err := service.Recalculate(m.Raw, store)
	if err != nil {
		return err
	}
	_, _, off := o.billingError(store)
	o.say("live pipeline dropped %d late events; batch replay finds %d wrong rows (%d clicks)", s.Dropped, len(diffs), off)
	if len(diffs) > 0 {
		d := diffs[0]
		o.say("e.g. %s %s filter=%s stored=%d raw=%d", clock(d.Key.Minute)[:5], d.Key.AdID, d.Key.Filter, d.Stored, d.Raw)
	}
	if err := service.Repair(store, diffs); err != nil {
		return err
	}
	after, err := service.Recalculate(m.Raw, store)
	if err != nil {
		return err
	}
	_, _, off = o.billingError(store)
	o.say("after repair: %d wrong rows, %d clicks off", len(after), off)
	return nil
}
