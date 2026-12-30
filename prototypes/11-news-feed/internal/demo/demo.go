package demo

import (
	"fmt"
	"io"
	"sync"
	"time"

	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/repository"
	"prototypes/11-news-feed/internal/service"
)

// Assumed costs of one round trip, used ONLY for the "modelled" column.
const (
	cacheRTT = 500 * time.Microsecond
	dbRTT    = 5 * time.Millisecond
)

type snapshot struct{ dbR, cacheR, cacheW int64 }

func take(s *repository.Stats) snapshot {
	return snapshot{s.DBReads.Load(), s.CacheReads.Load(), s.CacheWrites.Load()}
}

const (
	users       = 5000
	friends     = 40
	celebrities = 3
	active      = 2000 // users who opened the app recently and so have a feed
)

// Run plays every scenario.
func Run(out io.Writer) error {
	say := func(format string, args ...any) { fmt.Fprintf(out, format+"\n", args...) }
	step := func(title string) { say("\n=== %s ===", title) }

	step("1. Push vs pull vs hybrid on the same network")
	say("  %d users, each follows %d friends and %d stars (%d followers each); %d users are active",
		users, friends, celebrities, users, active)
	say("  %-16s %13s %13s %13s %11s %12s %12s", "strategy", "writes/normal", "writes/star",
		"feed entries", "read trips", "modelled", "measured CPU")
	for _, strat := range []service.Strategy{service.Push, service.Pull, service.Hybrid} {
		w := NewWorld(DefaultConfig(strat))
		Populate(w, users, friends, celebrities)
		for i := range active {
			w.Feed.Read(User(i), 0, 10) // creates the cached feed
		}
		cost := func(author domain.UserID) (int64, error) {
			before := take(w.Stats)
			if _, err := w.Feed.Publish(author, "hello from "+string(author)); err != nil {
				return 0, err
			}
			w.Feed.Settle()
			return w.Stats.CacheWrites.Load() - before.cacheW, nil
		}
		// Background posts so that feeds are not empty.
		for i := range 400 {
			if _, err := cost(User(i)); err != nil {
				return err
			}
		}
		normal, err := cost(User(4999))
		if err != nil {
			return err
		}
		star, err := cost(Celebrity(0))
		if err != nil {
			return err
		}
		const reads = 200
		before, begin := take(w.Stats), time.Now()
		for i := range reads {
			w.Feed.Read(User(i), 0, 10)
		}
		cpu := time.Since(begin) / reads
		after := take(w.Stats)
		db, cache := after.dbR-before.dbR, after.cacheR-before.cacheR
		modelled := (time.Duration(db)*dbRTT + time.Duration(cache)*cacheRTT) / reads
		say("  %-16s %13d %13d %13d %11.1f %12s %12s", strat, normal, star, w.Feeds.Entries(),
			float64(db+cache)/reads, modelled.Round(100*time.Microsecond), cpu.Round(time.Microsecond))
		w.Feed.Close()
	}
	say("  writes/x = feed-cache writes caused by ONE post. read trips = post, feed and graph store calls per feed read,")
	say("  (like counters and the mute list cost the same in every strategy and are left out),")
	say("  issued one after another; modelled = those calls x assumed %v cache / %v database.", cacheRTT, dbRTT)

	w := NewWorld(DefaultConfig(service.Hybrid))
	defer w.Feed.Close()
	Populate(w, 2000, 10, 1)

	step("2. A user who was away gets a feed rebuilt on demand")
	for i := range 21 {
		w.Feed.Graph.Follow("sleeper", User(i))
	}
	for i := range 21 {
		if _, err := w.Feed.Publish(User(i), fmt.Sprintf("post %d", i)); err != nil {
			return err
		}
	}
	w.Feed.Settle()
	for _, label := range []string{"first read (cold)", "second read (warm)"} {
		before := take(w.Stats)
		page := w.Feed.Read("sleeper", 0, 5)
		say("  %-19s %d posts, %d database reads", label, len(page.Items), w.Stats.DBReads.Load()-before.dbR)
	}

	step("3. Pagination while new posts keep arriving")
	first := w.Feed.Read("sleeper", 0, 5)
	seen := map[domain.PostID]bool{}
	for _, it := range first.Items {
		seen[it.ID] = true
	}
	for i := range 3 {
		w.Feed.Publish(User(i), "breaking news")
	}
	w.Feed.Settle()
	repeats := func(items []domain.FeedItem) (n int) {
		for _, it := range items {
			if seen[it.ID] {
				n++
			}
		}
		return
	}
	offsetPage := w.Feed.Read("sleeper", 0, 10).Items[5:] // "page 2 = skip 5"
	cursorPage := w.Feed.Read("sleeper", first.Next, 5).Items
	say("  page 2 with offset=5 repeats %d posts; with a cursor it repeats %d", repeats(offsetPage), repeats(cursorPage))

	step("4. Mute and delete are applied when reading; no feed is rewritten")
	top := w.Feed.Read("sleeper", 0, 5)
	writes := w.Stats.CacheWrites.Load()
	w.Feed.Posts.Delete(top.Items[0].ID)
	w.Feed.Graph.Mute("sleeper", top.Items[1].Author)
	after := w.Feed.Read("sleeper", 0, 5)
	say("  before: %d posts, after deleting one and muting one author: %d, feed writes: %d",
		len(top.Items), len(after.Items), w.Stats.CacheWrites.Load()-writes)

	step("5. A post goes viral: 500 readers miss the content cache at the same moment")
	p, err := w.Feed.Publish(Celebrity(0), "viral")
	if err != nil {
		return err
	}
	for _, coalesce := range []bool{false, true} {
		st := &repository.Stats{} // fresh, empty cache over a slow database
		slow := &slowPosts{PostRepository: repository.NewShardedPosts(4, st)}
		slow.Save(p)
		cache := repository.NewCachedPosts(slow, st)
		cache.Coalesce = coalesce
		var wg sync.WaitGroup
		for range 500 {
			wg.Go(func() { cache.Get([]domain.PostID{p.ID}) })
		}
		wg.Wait()
		say("  request coalescing %-5v -> %3d database reads", coalesce, st.DBReads.Load())
	}

	step("6. 1000 users like the same post at once (counter cache)")
	for _, naive := range []bool{true, false} {
		var c repository.CounterRepository = repository.NewMemoryCounters()
		name := "atomic update      "
		if naive {
			c = repository.NaiveCounters{MemoryCounters: repository.NewMemoryCounters()}
			name = "read-then-write    "
		}
		var wg sync.WaitGroup
		for i := range 1000 {
			wg.Go(func() { c.Like(p.ID, User(i)) })
		}
		wg.Wait()
		say("  %s count = %4d of 1000", name, c.Likes(p.ID))
	}

	step("7. Rate limit on publishing (30 per minute)")
	ok := 0
	for range 100 {
		if _, err := w.Feed.Publish("spammer", "buy now"); err == nil {
			ok++
		}
	}
	say("  100 attempts, %d accepted", ok)
	return nil
}

// slowPosts makes the database take a while, as under load.
type slowPosts struct{ repository.PostRepository }

func (s *slowPosts) Get(ids []domain.PostID) map[domain.PostID]domain.Post {
	time.Sleep(20 * time.Millisecond)
	return s.PostRepository.Get(ids)
}
