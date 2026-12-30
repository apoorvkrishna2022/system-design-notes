package service_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"prototypes/11-news-feed/internal/demo"
	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/service"
)

func newWorld(t *testing.T, s service.Strategy) *demo.World {
	cfg := demo.DefaultConfig(s)
	cfg.CelebrityAt, cfg.PostsPerMinute = 5, 1000
	w := demo.NewWorld(cfg)
	t.Cleanup(w.Feed.Close)
	return w
}

func ids(p domain.Page) (out []domain.PostID) {
	for _, it := range p.Items {
		out = append(out, it.ID)
	}
	return
}

// All three strategies must show exactly the same feed, across pages.
func TestStrategiesAgree(t *testing.T) {
	var want []domain.PostID
	for _, strat := range []service.Strategy{service.Push, service.Pull, service.Hybrid} {
		w := newWorld(t, strat)
		demo.Populate(w, 30, 5, 1)
		w.Feed.Read(demo.User(0), 0, 10) // warm, so later posts arrive by push
		var published []domain.PostID
		following := append(w.Feed.Graph.Following(demo.User(0)), demo.User(0))
		for i := range 60 {
			author := demo.User(i % 30)
			if i%7 == 0 {
				author = demo.Celebrity(0)
			}
			p, err := w.Feed.Publish(author, "x")
			if err != nil {
				t.Fatal(err)
			}
			if slices.Contains(following, author) {
				published = append(published, p.ID)
			}
		}
		w.Feed.Settle()
		var got []domain.PostID
		for cursor := domain.PostID(0); ; {
			page := w.Feed.Read(demo.User(0), cursor, 4)
			got = append(got, ids(page)...)
			if cursor = page.Next; cursor == 0 {
				break
			}
		}
		slices.Reverse(published)
		if !slices.Equal(got, published) {
			t.Fatalf("%s: got %d posts, want %d in newest-first order", strat, len(got), len(published))
		}
		if want == nil {
			want = got
		} else if len(want) != len(got) {
			t.Fatalf("%s differs from push", strat)
		}
	}
}

func TestCelebrityPostsAreNotCopied(t *testing.T) {
	w := newWorld(t, service.Hybrid)
	for i := range 10 {
		w.Feed.Graph.Follow(demo.User(i), "star")
		w.Feed.Read(demo.User(i), 0, 1)
	}
	w.Feed.Publish("star", "hi")
	w.Feed.Settle()
	if n := w.Stats.CacheWrites.Load(); n != 0 {
		t.Fatalf("%d feed writes for a celebrity post", n)
	}
	if got := w.Feed.Read(demo.User(3), 0, 5); len(got.Items) != 1 {
		t.Fatal("follower must still see it", got)
	}
}

func TestFollowShowsOlderPostsAndMuteHidesThem(t *testing.T) {
	w := newWorld(t, service.Push)
	w.Feed.Publish("bob", "old post")
	w.Feed.Read("ann", 0, 5)
	w.Feed.Follow("ann", "bob")
	if len(w.Feed.Read("ann", 0, 5).Items) != 1 {
		t.Fatal("follow should bring in older posts")
	}
	w.Feed.Graph.Mute("ann", "bob")
	if len(w.Feed.Read("ann", 0, 5).Items) != 0 {
		t.Fatal("muted author still visible")
	}
}

func TestConcurrentPublishAndColdReadLosesNothing(t *testing.T) {
	w := newWorld(t, service.Push)
	var want int
	for i := range 20 {
		w.Feed.Graph.Follow("ann", demo.User(i))
	}
	var wg sync.WaitGroup
	for i := range 20 {
		want++
		wg.Go(func() { w.Feed.Publish(demo.User(i), fmt.Sprint(i)) })
		if i == 10 {
			wg.Go(func() { w.Feed.Read("ann", 0, 50) })
		}
	}
	wg.Wait()
	w.Feed.Settle()
	if got := len(w.Feed.Read("ann", 0, 50).Items); got != want {
		t.Fatalf("got %d of %d", got, want)
	}
}

func TestPublishRules(t *testing.T) {
	cfg := demo.DefaultConfig(service.Push)
	cfg.PostsPerMinute = 2
	w := demo.NewWorld(cfg)
	defer w.Feed.Close()
	if _, err := w.Feed.Publish("a", ""); !errors.Is(err, domain.ErrBadPost) {
		t.Fatal(err)
	}
	w.Feed.Publish("a", "1")
	w.Feed.Publish("a", "2")
	if _, err := w.Feed.Publish("a", "3"); !errors.Is(err, domain.ErrRateLimited) {
		t.Fatal(err)
	}
}
