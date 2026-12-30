// Package demo is the narrated tour of the chapter.
package demo

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"prototypes/08-url-shortener/internal/app"
	"prototypes/08-url-shortener/internal/base62"
	"prototypes/08-url-shortener/internal/bloom"
	"prototypes/08-url-shortener/internal/domain"
	"prototypes/08-url-shortener/internal/lru"
	"prototypes/08-url-shortener/internal/ratelimit"
	"prototypes/08-url-shortener/internal/repository"
	"prototypes/08-url-shortener/internal/service"
	"sync"
	"time"
)

// browser behaves like a real one for redirects: a 301 is remembered and the
// shortener is not asked again; a 302 is asked every time.
type browser struct {
	base   string
	cached map[string]string
	client *http.Client
	asked  int
}

func newBrowser(base string) *browser {
	return &browser{base: base, cached: map[string]string{}, client: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (b *browser) click(code string) (string, error) {
	if to, ok := b.cached[code]; ok {
		return to, nil
	}
	b.asked++
	resp, err := b.client.Get(b.base + "/" + code)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	to := resp.Header.Get("Location")
	if resp.StatusCode == http.StatusMovedPermanently {
		b.cached[code] = to
	}
	return to, nil
}

func Run(w io.Writer) error {
	say := func(format string, a ...any) { fmt.Fprintf(w, format+"\n", a...) }
	title := func(s string) { say("\n== %s ==", s) }

	dir, err := os.MkdirTemp("", "shortener-demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	a, err := app.Build(dir, time.Millisecond)
	if err != nil {
		return err
	}
	defer a.Close()

	title("1. Base62 of a unique ID, and why we scramble it")
	say("ID 2009215674938 -> %q (the chapter's example)", base62.Encode(2009215674938))
	for id := uint64(100000); id < 100003; id++ {
		say("ID %d  plain=%-4s scrambled=%s", id, base62.Encode(id), base62.Encode(base62.Scramble(id)))
	}
	say("Plain codes can be enumerated by guessing the next one; scrambled codes cannot be guessed by eye.")
	say("Trade-off: scrambling spreads IDs over all 62^7 values, so codes are almost always 7 characters from day one.")

	title("2. The alternative: hash + collision resolution, with and without a bloom filter")
	const n = 20000
	filter := bloom.New(n*2, 0.01)
	plain := service.NewHashShortener(repository.MemoryCodeTable{}, 3, nil)
	bloomed := service.NewHashShortener(repository.MemoryCodeTable{}, 3, filter)
	strong := service.NewHashShortener(repository.MemoryCodeTable{}, 3, nil)
	strong.Hash = service.MD5Hash
	for i := 0; i < n; i++ {
		u := fmt.Sprintf("https://example.com/article/%d", i)
		plain.Shorten(u)
		bloomed.Shorten(u)
		strong.Shorten(u)
	}
	say("%d URLs into 3-character codes (62^3 = 238328 slots, deliberately small):", n)
	say("  CRC32, no filter  : %d collisions, %d database lookups", plain.Collision, plain.DBLookups)
	say("  CRC32 + bloom     : %d collisions, %d database lookups (filter uses %d KB)",
		bloomed.Collision, bloomed.DBLookups, filter.SizeBytes()/1024)
	say("  MD5,   no filter  : %d collisions; a better hash cannot fix a small code space", strong.Collision)
	say("  base62 of an ID   : 0 collisions by construction")

	title("3. A race: two servers shorten the same URL at the same moment")
	naive := repository.NewCheckThenActIndex()
	var mu sync.Mutex
	var wg sync.WaitGroup
	codes := map[string]int{}
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { // BAD implementation of URLIndex
			defer wg.Done()
			naive.Claim("https://example.com/launch", base62.Encode(uint64(i)))
		}()
		go func() { // GOOD: the sharded store's unique constraint
			defer wg.Done()
			l, err := a.Shortener.Shorten("https://example.com/launch", "", 0)
			if err == nil {
				mu.Lock()
				codes[l.Code]++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	say("check-then-insert  : 50 concurrent requests had %d requests each believe it was first", naive.Writes)
	say("unique constraint  : 50 concurrent requests received %d distinct code(s)", len(codes))

	title("4. 301 vs 302: who sees the second click?")
	for _, status := range []int{301, 302} {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		srv := &http.Server{Handler: a.Handler(100, 100, status)}
		go srv.Serve(ln)
		link, err := a.Shortener.Shorten(fmt.Sprintf("https://example.com/promo-%d", status), "", 0)
		if err != nil {
			return err
		}
		b := newBrowser("http://" + ln.Addr().String())
		for i := 0; i < 5; i++ {
			if _, err := b.click(link.Code); err != nil {
				return err
			}
		}
		a.Analytics.Flush()
		st, _ := a.Analytics.Stats(link.Code)
		say("%d: user clicked 5 times, server was asked %d time(s), analytics counted %d", status, b.asked, st.Clicks)
		srv.Close()
	}
	say("301 saves server load; 302 keeps the data. Pick by which the business needs.")

	title("5. Cache: a hot link, then a stampede")
	hot, err := a.Shortener.Shorten("https://example.com/viral", "viral", 0)
	if err != nil {
		return err
	}
	for _, coalesce := range []bool{false, true} {
		a.ColdCache()
		// The comparison is plain cache-aside: on a miss, load and fill.
		plainCache := lru.New(1000, time.Now)
		before := a.Store.Reads.Load()
		start := make(chan struct{})
		for i := 0; i < 500; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if coalesce {
					a.Shortener.Resolve(hot.Code)
				} else {
					if _, ok := plainCache.Get(hot.Code); !ok {
						if l, err := a.Store.Find(hot.Code); err == nil {
							plainCache.Put(hot.Code, l.LongURL, time.Minute)
						}
					}
				}
			}()
		}
		close(start)
		wg.Wait()
		say("500 simultaneous requests, request coalescing %-5v -> %d database reads", coalesce, a.Store.Reads.Load()-before)
	}
	before := a.Store.Reads.Load()
	for i := 0; i < 1000; i++ {
		a.Shortener.Resolve("nope" + base62.Encode(uint64(i)))
	}
	say("1000 requests for codes that do not exist -> %d database reads (bloom filter)", a.Store.Reads.Load()-before)

	title("6. Rate limiter: 5 req/s with a burst of 10")
	clock := time.Unix(0, 0)
	lim := ratelimit.New(5, 10, func() time.Time { return clock })
	burst := func(n int) (ok int) {
		for i := 0; i < n; i++ {
			if allowed, _ := lim.Allow("203.0.113.7"); allowed {
				ok++
			}
		}
		return
	}
	say("bot sends 100 requests at once : %d allowed", burst(100))
	clock = clock.Add(time.Second)
	say("one second later, 100 more     : %d allowed", burst(100))

	title("7. Analytics off the hot path")
	slow := service.NewAnalytics(repository.NewMemoryStats(), 100, 2*time.Millisecond)
	t0 := time.Now()
	for i := 0; i < 500; i++ {
		slow.Record(domain.Click{Code: "x", At: t0})
	}
	enqueue := time.Since(t0)
	slow.Close()
	st, dropped := slow.Stats("x")
	say("500 clicks recorded in %v although each takes >=2ms to store (inline: >=1s)", enqueue.Round(time.Microsecond))
	say("queue of 100 overflowed: %d counted, %d dropped. Redirects never waited.", st.Clicks, dropped)

	title("8. A database primary dies")
	var links []domain.Link
	for i := 0; i < 40; i++ {
		l, err := a.Shortener.Shorten(fmt.Sprintf("https://example.com/page/%d", i), "", 0)
		if err != nil {
			return err
		}
		links = append(links, l)
	}
	a.Store.SetPrimaryDown(0, true)
	a.ColdCache()
	reads, writeFails := 0, 0
	for i, l := range links {
		if _, err := a.Shortener.Resolve(l.Code); err == nil {
			reads++
		}
		if _, err := a.Shortener.Shorten(fmt.Sprintf("https://example.com/new/%d", i), "", 0); err != nil {
			writeFails++
		}
	}
	say("shard 0 primary down: %d/40 redirects still work (replica), %d/40 new links rejected", reads, writeFails)
	say("Reads are 10x writes, so keeping reads alive matters most. Promoting the replica would restore writes.")
	a.Store.SetPrimaryDown(0, false)

	title("9. Crash and restart")
	if err := a.Store.TearLogs(); err != nil { // a crash halfway through an append
		return err
	}
	restarted, err := app.Build(dir, 0)
	if err != nil {
		return err
	}
	defer restarted.Close()
	recovered := 0
	for _, l := range links {
		if got, err := restarted.Shortener.Resolve(l.Code); err == nil && got.LongURL == l.LongURL {
			recovered++
		}
	}
	fresh, err := restarted.Shortener.Shorten("https://example.com/after-restart", "", 0)
	if err != nil {
		return err
	}
	say("torn record discarded on replay (length + CRC framing); %d/40 links recovered from the write-ahead log", recovered)
	say("new code after restart: %s (counter resumes past leased blocks, %d lease calls before the crash)", fresh.Code, a.Counter.Calls)
	return nil
}
