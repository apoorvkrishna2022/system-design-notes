package repository

import (
	"slices"
	"sync"
	"testing"

	"prototypes/11-news-feed/internal/domain"
)

func TestFeedIsSortedBoundedAndIdempotent(t *testing.T) {
	f := NewMemoryFeeds(3, &Stats{})
	if f.Insert("u", 1) {
		t.Fatal("no feed yet: insert must be skipped")
	}
	f.Create("u")
	for _, id := range []domain.PostID{5, 1, 4, 4, 2} {
		f.Insert("u", id)
	}
	got, _ := f.Before("u", 0, 10)
	if !slices.Equal(got, []domain.PostID{5, 4, 2}) {
		t.Fatal(got)
	}
	if got, _ = f.Before("u", 4, 10); !slices.Equal(got, []domain.PostID{2}) {
		t.Fatal(got)
	}
}

func TestLikesCountOncePerUser(t *testing.T) {
	c := NewMemoryCounters()
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { c.Like(1, "a"); c.Like(1, "b") })
	}
	wg.Wait()
	if c.Likes(1) != 2 {
		t.Fatal(c.Likes(1))
	}
}

func TestShardedPostsKeepAuthorOrder(t *testing.T) {
	s := NewShardedPosts(4, &Stats{})
	for _, id := range []domain.PostID{3, 1, 2} {
		s.Save(domain.Post{ID: id, Author: "a"})
	}
	s.Delete(2)
	if got := s.RecentByAuthor("a", 5); !slices.Equal(got, []domain.PostID{3, 1}) {
		t.Fatal(got)
	}
}
