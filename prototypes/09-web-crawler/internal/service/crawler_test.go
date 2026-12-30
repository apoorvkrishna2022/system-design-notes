package service_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"prototypes/09-web-crawler/internal/app"
	"prototypes/09-web-crawler/internal/service"
)

func TestCrawlGuarantees(t *testing.T) {
	opt := app.Defaults()
	opt.ContentDir = t.TempDir()
	a := app.Build(opt)
	a.Crawler.Run(context.Background())
	stats, order := a.Crawler.Results()
	n, gap, forbidden := a.Web.Load()
	if n != 1 || gap < opt.Config.Delay {
		t.Fatalf("politeness broken: concurrency %d, gap %v", n, gap)
	}
	if forbidden != 0 {
		t.Fatal("robots.txt violated")
	}
	seen := map[string]bool{}
	for _, u := range order {
		if seen[u] {
			t.Fatal("fetched twice:", u)
		}
		seen[u] = true
		if strings.HasPrefix(u, "http://down.test") {
			t.Fatal("crawled a host whose robots.txt is unreachable")
		}
	}
	if !seen["http://shop.test/private/catalogue"] || !seen["http://news.test/story/23"] {
		t.Fatal("missed an allowed page")
	}
	if stats.ExactDup < 15 || stats.NearDup < 2 || stats.Timeouts == 0 {
		t.Fatalf("%+v", stats)
	}
	if urls, _ := a.Content.Stored(); len(urls) != stats.Unique {
		t.Fatal("duplicates were stored")
	}
}

func TestResumeLosesNothing(t *testing.T) {
	opt := app.Defaults()
	opt.Checkpoint = filepath.Join(t.TempDir(), "cp")
	opt.Config.Every, opt.Config.MaxPages = 10, 50
	first := app.Build(opt)
	first.Crawler.Run(context.Background())
	opt.Config.MaxPages, opt.NoSeeds = 0, true
	second := app.Build(opt)
	if _, err := second.Crawler.Resume(); err != nil {
		t.Fatal(err)
	}
	second.Crawler.Run(context.Background())
	got := map[string]bool{}
	for _, a := range []*app.App{first, second} {
		_, order := a.Crawler.Results()
		for _, u := range order {
			got[u] = true
		}
	}
	// Which of two identical sites counts as the original depends on timing,
	// so check hosts that have no duplicates.
	for _, want := range []string{"http://news.test/story/23", "http://blog.test/post/11", "http://shop.test/item/19"} {
		if !got[want] {
			t.Fatal("lost after resume:", want)
		}
	}
}

func TestTrapLimits(t *testing.T) {
	l := service.Limits{MaxRepeats: 2, MaxDepth: 3}
	if l.Check("http://a.test/a/b/a/b/a/", 1, 0) != "repeating-path" || l.Check("http://a.test/x", 4, 0) != "too-deep" {
		t.Fatal("limits")
	}
	opt := app.Defaults()
	opt.Config.Timeout = 30 * time.Millisecond
	a := app.Build(opt)
	a.Crawler.Run(context.Background())
	if stats, _ := a.Crawler.Results(); stats.Rejected["too-deep"] == 0 || stats.Rejected["repeating-path"] == 0 {
		t.Fatal("traps not cut", stats.Rejected)
	}
}

func TestAdaptiveRecrawlBeatsFixed(t *testing.T) {
	rates := []int{2, 0, 0, 0, 0}
	f := service.SimulateRecrawl(rates, 500, 10, false)
	a := service.SimulateRecrawl(rates, 500, 10, true)
	if a.Stale >= f.Stale || a.Fetches >= f.Fetches*2 {
		t.Fatal(f, a)
	}
}
