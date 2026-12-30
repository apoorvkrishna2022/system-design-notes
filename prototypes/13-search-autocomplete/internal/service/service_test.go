package service

import (
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"prototypes/13-search-autocomplete/internal/domain"
	"prototypes/13-search-autocomplete/internal/repository"
	"prototypes/13-search-autocomplete/internal/shardmap"
)

func items(queries ...string) []domain.Suggestion {
	var out []domain.Suggestion
	for i, q := range queries {
		out = append(out, domain.Suggestion{Query: q, Score: float64(len(queries) - i)})
	}
	return out
}

func queries(s []domain.Suggestion) (out []string) {
	for _, x := range s {
		out = append(out, x.Query)
	}
	return
}

func TestFilterStillReturnsFiveAndIsRemovedOnRebuild(t *testing.T) {
	s := &Suggester{Filter: &Filter{}}
	s.Publish(items("ta", "tb bad", "tc", "td", "te", "tf", "tbadge"))
	s.Filter.Block("bad")
	got, err := s.Suggest("t")
	if err != nil || !slices.Equal(queries(got), []string{"ta", "tc", "td", "te", "tf"}) {
		t.Fatal(got, err)
	}
	if !s.Filter.Allows("tbadge") {
		t.Fatal("blocked a word that merely contains the term")
	}
	if s.Publish(items("ta", "tb bad")).Terms != 1 {
		t.Fatal("blocked query still in the trie")
	}
}

func TestSwapNeverExposesPartialIndex(t *testing.T) {
	s := &Suggester{Filter: &Filter{}}
	data := items("aa", "ab", "ac", "ad", "ae", "af")
	s.Publish(data)
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if got, _ := s.Suggest("a"); len(got) != 5 {
					t.Error("partial result", got)
					return
				}
			}
		}()
	}
	for range 200 {
		s.Publish(data)
	}
	close(stop)
	wg.Wait()
}

func TestDecayLetsTrendsWinAndSamplingWeights(t *testing.T) {
	log, err := repository.OpenFileLog(filepath.Join(t.TempDir(), "log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	now := time.Unix(1_000_000, 0)
	c := &Collector{Log: log}
	for range 100 {
		c.Record("Old  Favourite", now.Add(-10*24*time.Hour))
	}
	for range 30 {
		c.Record("breaking news", now)
	}
	all, _ := Aggregate(log, now, 0, 1)
	recent, _ := Aggregate(log, now, 24*time.Hour, 0.01)
	if all[0].Query != "old favourite" || recent[0].Query != "breaking news" {
		t.Fatal(all, recent)
	}
	sampled := &Collector{Log: log, SampleEvery: 10}
	for range 100 {
		sampled.Record("sampled", now)
	}
	all, _ = Aggregate(log, now, 0, 1)
	for _, s := range all {
		if s.Query == "sampled" && s.Score != 100 {
			t.Fatal("sample weight", s.Score)
		}
	}
}

func TestClusterMatchesSingleNodeAndFailsOver(t *testing.T) {
	data := items("apple", "banana", "bread", "cat", "cow", "dog", "duck", "egg", "car")
	single := &Suggester{Filter: &Filter{}}
	single.Publish(data)
	load := map[string]float64{}
	for _, d := range data {
		load[shardmap.Key(d.Query)] += d.Score
	}
	c := NewCluster(shardmap.Balanced(load, 3), 2, data, &Filter{})
	check := func() {
		for _, p := range []string{"a", "b", "br", "c", "ca", "co", "d", "du", "e", "z"} {
			want, _ := single.Suggest(p)
			got, err := c.Suggest(p)
			if err != nil || !slices.Equal(got, want) {
				t.Fatal(p, got, want, err)
			}
		}
	}
	check()
	for _, group := range c.Shards {
		group[0].SetDown(true)
	}
	check()
	c.Shards[0][1].SetDown(true)
	if _, err := c.Suggest("apple"); err != domain.ErrShardDown {
		t.Fatal(err)
	}
}

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{"  New   York ": "new york ", "c++": "", "NEW": "new"} {
		if got := domain.Normalize(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}
