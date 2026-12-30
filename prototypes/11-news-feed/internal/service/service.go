// Package service holds the business logic: publishing, fan-out and feed
// building. It depends only on repository interfaces.
package service

import (
	"sync"
	"time"

	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/queue"
	"prototypes/11-news-feed/internal/ratelimit"
	"prototypes/11-news-feed/internal/repository"
)

// Strategy decides who does the work of building feeds.
type Strategy string

const (
	Push   Strategy = "fanout-on-write" // copy the id to every follower when posting
	Pull   Strategy = "fanout-on-read"  // collect from followees when reading
	Hybrid Strategy = "hybrid"          // push, except for very popular authors
)

// IDGenerator makes time-ordered post ids.
type IDGenerator interface{ Next() uint64 }

// Deps are the collaborators, injected by main, the demo or a test.
type Deps struct {
	Posts    repository.PostRepository
	Graph    repository.GraphRepository
	Feeds    repository.FeedRepository
	Counters repository.CounterRepository
	IDs      IDGenerator
}

// Config tunes the service.
type Config struct {
	Strategy       Strategy
	CelebrityAt    int // follower count from which an author is pulled (hybrid)
	Workers        int
	BatchSize      int // followers per queue message
	FeedLength     int // ids rebuilt into a cold feed
	PostsPerMinute int
}

type fanoutJob struct {
	post      domain.PostID
	followers []domain.UserID
}

// Feed is the news feed service together with its fan-out workers.
type Feed struct {
	Deps
	cfg     Config
	jobs    *queue.Queue[fanoutJob]
	limiter *ratelimit.Limiter
	wg      sync.WaitGroup
	// celebrity is sticky: once an author's posts were not pushed, readers must
	// keep pulling them even if the follower count later drops.
	celebrity sync.Map
}

// New starts the fan-out workers.
func New(d Deps, c Config) *Feed {
	f := &Feed{Deps: d, cfg: c, jobs: queue.New[fanoutJob](1024),
		limiter: ratelimit.New(c.PostsPerMinute, time.Minute)}
	for range c.Workers {
		f.wg.Go(f.work)
	}
	return f
}

// Close drains the queue and stops the workers.
func (f *Feed) Close() {
	f.jobs.Close()
	f.wg.Wait()
}

// Settle waits until all fan-out so far has been applied.
func (f *Feed) Settle() { f.jobs.WaitIdle() }

func (f *Feed) work() {
	for {
		job, ok := f.jobs.Consume()
		if !ok {
			return
		}
		for _, u := range job.followers {
			f.Feeds.Insert(u, job.post) // skipped for users with no cached feed
		}
		f.jobs.Ack()
	}
}

func (f *Feed) isPulled(author domain.UserID) bool {
	switch f.cfg.Strategy {
	case Pull:
		return true
	case Push:
		return false
	}
	_, ok := f.celebrity.Load(author)
	return ok
}

// Publish stores a post and schedules its fan-out. It returns as soon as the
// jobs are queued; followers see the post shortly afterwards.
func (f *Feed) Publish(author domain.UserID, content string) (domain.Post, error) {
	if len(content) == 0 || len(content) > 500 {
		return domain.Post{}, domain.ErrBadPost
	}
	if !f.limiter.Allow(string(author), time.Now()) {
		return domain.Post{}, domain.ErrRateLimited
	}
	if f.cfg.Strategy == Hybrid && f.Graph.FollowerCount(author) >= f.cfg.CelebrityAt {
		f.celebrity.Store(author, true)
	}
	p := domain.Post{ID: domain.PostID(f.IDs.Next()), Author: author, Content: content}
	f.Posts.Save(p)
	f.Feeds.Insert(author, p.ID) // you see your own post immediately
	if f.isPulled(author) {
		return p, nil
	}
	followers := f.Graph.Followers(author)
	for len(followers) > 0 {
		n := min(f.cfg.BatchSize, len(followers))
		f.jobs.Publish(fanoutJob{p.ID, followers[:n]})
		followers = followers[n:]
	}
	return p, nil
}

// Follow adds an edge and drops the cached feed, so it is rebuilt with the new
// author's older posts on the next read.
func (f *Feed) Follow(follower, followee domain.UserID) {
	f.Graph.Follow(follower, followee)
	f.Feeds.Drop(follower)
}

// Like records a like and returns the new count.
func (f *Feed) Like(u domain.UserID, id domain.PostID) (int, error) {
	if _, ok := f.Posts.Get([]domain.PostID{id})[id]; !ok {
		return 0, domain.ErrNotFound
	}
	return f.Counters.Like(id, u), nil
}
