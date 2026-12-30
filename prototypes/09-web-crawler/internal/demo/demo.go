// Package demo is the narrated tour of the chapter.
package demo

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"prototypes/09-web-crawler/internal/app"
	"prototypes/09-web-crawler/internal/bloom"
	"prototypes/09-web-crawler/internal/domain"
	"prototypes/09-web-crawler/internal/hashfn"
	"prototypes/09-web-crawler/internal/hashring"
	"prototypes/09-web-crawler/internal/repository"
	"prototypes/09-web-crawler/internal/service"
	"prototypes/09-web-crawler/internal/urlnorm"
)

func crawl(o app.Options) *app.App {
	a := app.Build(o)
	a.Crawler.Run(context.Background())
	return a
}

func Run(out io.Writer) error {
	say := func(format string, a ...any) { fmt.Fprintf(out, format+"\n", a...) }
	title := func(s string) { say("\n== %s ==", s) }
	dir, err := os.MkdirTemp("", "crawler-demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	title("1. Politeness: a plain FIFO versus per-host back queues")
	naive := app.Defaults()
	naive.Naive, naive.Config.MaxPages = true, 250
	bad := crawl(naive)
	good := app.Defaults()
	good.ContentDir = dir
	a := crawl(good)
	for _, v := range []struct {
		name string
		app  *app.App
	}{{"plain FIFO, ignores robots.txt", bad}, {"Mercator frontier             ", a}} {
		n, gap, forbidden := v.app.Web.Load()
		say("%s: up to %d simultaneous requests to one host, closest two %v apart, %d forbidden URLs fetched",
			v.name, n, gap.Round(10*time.Microsecond), forbidden)
	}

	title("2. One full polite crawl of the fake web")
	s, order := a.Crawler.Results()
	_, stored := a.Content.Stored()
	say("fetched %d URLs: %d unique pages stored (%d KB), %d exact duplicates, %d near duplicates",
		s.Fetched, s.Unique, stored/1024, s.ExactDup, s.NearDup)
	say("errors %d, of which timeouts %d (slow.test never answers in time, gone.test has no DNS record)", s.Errors, s.Timeouts)
	say("robots.txt blocked %d URLs (shop.test private area and PDF; hosts whose robots.txt is unreachable or 503)", s.RobotsBlocked)
	say("spider traps cut off: %v", s.Rejected)
	say("plug-ins: copyright monitor found the protected text at %v; image module saw %d image(s)", a.Monitor.Hits(), a.Images.Count())

	title("3. What the trap limits are for")
	open := app.Defaults()
	open.Config.Limits, open.Config.MaxPages = service.Limits{}, 500
	_, trappedOrder := crawl(open).Crawler.Results()
	trapped := 0
	for _, u := range trappedOrder {
		if _, h, _ := urlnorm.Normalize(u, u); h == "calendar.test" || h == "forum.test" {
			trapped++
		}
	}
	say("limits off: stopped by hand at %d fetches, %d of them (%d%%) inside the calendar and forum traps",
		len(trappedOrder), trapped, 100*trapped/len(trappedOrder))
	say("limits on : the crawl ended by itself after %d fetches", s.Fetched)

	title("4. DNS cache")
	noCache := app.Defaults()
	noCache.NoDNSCache = true
	say("lookups without cache: %d, with cache: %d", crawl(noCache).DNS.Lookups(), a.DNS.Lookups())

	title("5. Priority: front queues let important URLs jump the line")
	f := repository.NewMercator(2)
	for i := 0; i < 300; i++ {
		p := 2
		if i >= 270 {
			p = 0 // the important ones arrive LAST
		}
		h := fmt.Sprintf("h%d.test", i)
		f.Add(domain.Task{URL: h, Host: h, Priority: p})
	}
	position := 0
	for i := 0; i < 300; i++ {
		task, ok := f.Next(context.Background())
		if !ok {
			break
		}
		if task.Priority == 0 {
			position += i
		}
		f.Done(task, 0)
	}
	say("30 high priority URLs added after 270 low ones: average crawl position %d of 300 (FIFO would be 284)", position/30)

	title("6. Crash and resume from a checkpoint")
	cp := app.Defaults()
	cp.Checkpoint, cp.Config.Every, cp.Config.MaxPages = filepath.Join(dir, "checkpoint.json"), 20, 75
	_, first := crawl(cp).Crawler.Results() // "crashes" after 75 pages
	cp.Config.MaxPages, cp.NoSeeds = 0, true
	resumed := app.Build(cp)
	pending, err := resumed.Crawler.Resume()
	if err != nil {
		return err
	}
	resumed.Crawler.Run(context.Background())
	_, second := resumed.Crawler.Results()
	before := map[string]bool{}
	for _, u := range first {
		before[u] = true
	}
	again, total := 0, len(before)
	for _, u := range second {
		if before[u] {
			again++
		} else {
			total++
		}
	}
	say("crashed after %d pages; last checkpoint held %d pending URLs", len(first), pending)
	say("after resume: %d more fetches, %d of them repeats, %d distinct URLs in total (uninterrupted run: %d)",
		len(second), again, total, len(order))

	title("7. Recrawl for freshness")
	var rates []int // 100 pages: a few change often, most never
	for i := 0; i < 100; i++ {
		rates = append(rates, []int{5, 50, 500, 0, 0, 0, 0, 0, 0, 0}[i%10])
	}
	adaptive := service.SimulateRecrawl(rates, 1000, 10, true)
	// A fair comparison gives the fixed schedule the same download budget.
	interval := max(1, 1000*len(rates)/adaptive.Fetches)
	fixed := service.SimulateRecrawl(rates, 1000, interval, false)
	say("every %d ticks: %5d downloads, %.1f%% of stored pages stale on average", interval, fixed.Fetches, 100*fixed.Stale)
	say("adaptive     : %5d downloads, %.1f%% stale", adaptive.Fetches, 100*adaptive.Stale)

	title("8. URL seen? at scale: exact set versus bloom filter")
	const n = 200000
	filter := bloom.New(n, 0.01)
	var seen repository.SeenSet = repository.BloomSeen{Filter: filter}
	exactBytes, lost := 0, 0
	for i := 0; i < n; i++ {
		u := fmt.Sprintf("http://site%d.test/page/%d", i%1000, i)
		exactBytes += len(u) + 16 // string bytes plus header, ignoring map overhead
		if seen.Contains(u) {
			lost++
		}
		seen.Add(u)
	}
	say("%d distinct URLs: exact set >= %d KB, bloom filter %d KB, but %d new URLs (%.2f%%) wrongly skipped",
		n, exactBytes/1024, len(filter.Bits)*8/1024, lost, 100*float64(lost)/n)

	title("9. Many crawler machines: consistent hashing of hosts")
	nodes := []string{"crawler-a", "crawler-b", "crawler-c", "crawler-d"}
	all, three := hashring.New(nodes, 200), hashring.New(nodes[:3], 200)
	moved, modMoved := 0, 0
	for i := 0; i < 10000; i++ {
		h := fmt.Sprintf("host%d.test", i)
		if all.Node(h) != three.Node(h) {
			moved++
		}
		if hashfn.Sum64(h)%4 != hashfn.Sum64(h)%3 {
			modMoved++
		}
	}
	say("one of 4 crawlers dies: ring moves %d%% of hosts, hash mod N would move %d%%", moved/100, modMoved/100)
	return nil
}
