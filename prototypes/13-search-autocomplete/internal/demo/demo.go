// Package demo is the narrated tour of the chapter.
package demo

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"prototypes/13-search-autocomplete/internal/domain"
	"prototypes/13-search-autocomplete/internal/repository"
	"prototypes/13-search-autocomplete/internal/service"
	"prototypes/13-search-autocomplete/internal/shardmap"
)

func names(list []domain.Suggestion) string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = s.Query
	}
	return "[" + strings.Join(out, ", ") + "]"
}

func Run(w io.Writer) error {
	say := func(format string, a ...any) { fmt.Fprintf(w, format+"\n", a...) }
	title := func(s string) { say("\n== %s ==", s) }
	dir, err := os.MkdirTemp("", "autocomplete-demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	now := time.Unix(1_800_000_000, 0)

	title("1. Data gathering: search log -> aggregate -> build trie")
	log, err := repository.OpenFileLog(filepath.Join(dir, "queries.log"))
	if err != nil {
		return err
	}
	defer log.Close()
	if err := Generate(&service.Collector{Log: log}, 200000, now, 1); err != nil {
		return err
	}
	table, err := service.Aggregate(log, now, 0, 2)
	if err != nil {
		return err
	}
	s := &service.Suggester{Filter: &service.Filter{}}
	t0 := time.Now()
	index := s.Publish(table)
	say("200000 searches (%d KB of log) -> %d distinct queries -> trie of %d nodes built in %v",
		log.Size()/1024, index.Terms, index.Nodes, time.Since(t0).Round(time.Millisecond))
	for _, p := range []string{"t", "tw", "how "} {
		got, err := s.Suggest(p)
		if err != nil {
			return err
		}
		say("  %-6q -> %s", p, names(got))
	}

	title("2. Cached top-k versus walking the subtree")
	for _, p := range []string{"t", "tw", "twitc"} {
		const rounds = 300
		var visited int
		t0 := time.Now()
		for range rounds {
			_, visited = index.TopByTraversal(p, 5)
		}
		slow := time.Since(t0) / rounds
		t0 = time.Now()
		for range rounds {
			index.Top(p, 5)
		}
		fast := time.Since(t0) / rounds
		say("prefix %-7q traversal: %5d nodes, %9v | cached: %d nodes, %v", p, visited, slow, len(p)+1, fast)
	}

	title("3. Refreshing the index: in place versus build-and-swap")
	bad := &service.InPlaceIndex{}
	bad.Refresh(table, nil)
	say("before refresh, in-place index says %q -> %s", "tw", names(bad.Suggest("tw")))
	// Put the popular queries last so that halfway through they are missing.
	reversed := make([]domain.Suggestion, len(table))
	for i, it := range table {
		reversed[len(table)-1-i] = it
	}
	say("(the new data is loaded least popular first, so the worst moment is easy to see)")
	bad.Refresh(reversed, func() {
		say("during the in-place rebuild a user sees            -> %s", names(bad.Suggest("tw")))
		got, _ := s.Suggest("tw")
		say("during a build-and-swap rebuild a user still sees  -> %s", names(got))
		s.Publish(table)
	})

	title("4. Trending queries: weekly totals versus time decay")
	trend := &service.Collector{Log: log}
	for i := range 900 { // a burst in the last hour
		if err := trend.Record("tornado warning", now.Add(-time.Duration(i)*time.Second*4)); err != nil {
			return err
		}
	}
	for _, v := range []struct {
		name     string
		halfLife time.Duration
	}{{"all history equal", 0}, {"6 hour half-life ", 6 * time.Hour}} {
		tb, err := service.Aggregate(log, now, v.halfLife, 0.1)
		if err != nil {
			return err
		}
		x := &service.Suggester{Filter: &service.Filter{}}
		x.Publish(tb)
		got, _ := x.Suggest("t")
		say("%s: %q -> %s", v.name, "t", names(got))
	}

	title("5. Filter layer")
	before, _ := s.Suggest("tw")
	s.Filter.Block("twitch")
	after, _ := s.Suggest("tw")
	noSpares := s.Filter.Apply(s.Index().Top("tw", domain.Results), domain.Results)
	say("before            : %s", names(before))
	say("block \"twitch\"    : %s (takes effect at once, spares fill the gap)", names(after))
	say("if only 5 cached  : %s (%d results)", names(noSpares), len(noSpares))
	rebuilt := s.Publish(table)
	say("after next build the blocked query is gone from the trie itself: %d -> %d queries", index.Terms, rebuilt.Terms)

	title("6. Sharding by prefix")
	load := map[string]float64{}
	total := 0.0
	for _, it := range table {
		load[shardmap.Key(it.Query)] += it.Score
		total += it.Score
	}
	var balanced shardmap.Map
	for _, v := range []struct {
		name string
		m    shardmap.Map
	}{{"equal letter ranges", shardmap.Alphabetical(4)}, {"balanced by traffic", shardmap.Balanced(load, 4)}} {
		per := make([]float64, v.m.Shards())
		for k, x := range load {
			per[v.m.Shard(k)] += x
		}
		parts := make([]string, len(per))
		for i, x := range per {
			parts[i] = fmt.Sprintf("%2.0f%%", 100*x/total)
		}
		say("%s: shards start at %q, traffic %s", v.name, v.m.Starts, strings.Join(parts, " / "))
		balanced = v.m
	}

	title("7. A server dies")
	cluster := service.NewCluster(balanced, 2, table, &service.Filter{})
	ask := func(p string) string {
		got, err := cluster.Suggest(p)
		if err != nil {
			return err.Error()
		}
		return names(got)
	}
	victim := balanced.Shard("tw")
	cluster.Shards[victim][0].SetDown(true)
	say("one replica of shard %d down : tw -> %s", victim, ask("tw"))
	cluster.Shards[victim][1].SetDown(true)
	say("both replicas down           : tw -> %s", ask("tw"))
	say("other shards are unaffected  : co -> %s", ask("co"))

	title("8. Sampling the log")
	full, err := repository.OpenFileLog(filepath.Join(dir, "full.log"))
	if err != nil {
		return err
	}
	defer full.Close()
	sampled, err := repository.OpenFileLog(filepath.Join(dir, "sampled.log"))
	if err != nil {
		return err
	}
	defer sampled.Close()
	for _, v := range []*service.Collector{{Log: full}, {Log: sampled, SampleEvery: 20}} {
		if err := Generate(v, 200000, now, 1); err != nil {
			return err
		}
	}
	var tops [][]domain.Suggestion
	for _, l := range []*repository.FileLog{full, sampled} {
		tb, err := service.Aggregate(l, now, 0, 2)
		if err != nil {
			return err
		}
		tops = append(tops, tb[:20])
		say("%5d KB of log -> top 3 overall %s", l.Size()/1024, names(tb[:3]))
	}
	in := map[string]bool{}
	for _, x := range tops[0] {
		in[x.Query] = true
	}
	same := 0
	for _, x := range tops[1] {
		if in[x.Query] {
			same++
		}
	}
	say("logging 1 in 20 keeps %d of the true top 20", same)

	title("9. Trie DB: serialised trie versus prefix -> suggestions table")
	for _, v := range []struct {
		name string
		db   repository.TrieDB
	}{{"serialised trie (document store)", repository.TrieFile(filepath.Join(dir, "trie.bin"))},
		{"prefix table (key-value store)  ", repository.PrefixTable(filepath.Join(dir, "table.json"))}} {
		n, err := v.db.Save(table)
		if err != nil {
			return err
		}
		t0 := time.Now()
		loaded, err := v.db.Load()
		if err != nil {
			return err
		}
		say("%s: %5d KB, %d queries reloaded in %v", v.name, n/1024, len(loaded), time.Since(t0).Round(100*time.Microsecond))
	}
	return nil
}
