// Package demo builds a small social network and runs the narrated scenarios.
package demo

import (
	"fmt"
	"math/rand/v2"

	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/idgen"
	"prototypes/11-news-feed/internal/repository"
	"prototypes/11-news-feed/internal/service"
)

// World is one complete feed system with its stores exposed for inspection.
type World struct {
	Feed  *service.Feed
	Stats *repository.Stats
	Feeds *repository.MemoryFeeds
}

// DefaultConfig returns the settings used by demo and server.
func DefaultConfig(s service.Strategy) service.Config {
	return service.Config{Strategy: s, CelebrityAt: 1000, Workers: 8, BatchSize: 500, FeedLength: 200, PostsPerMinute: 30}
}

// NewWorld wires repositories into a service.
func NewWorld(cfg service.Config) *World {
	st := &repository.Stats{}
	posts := repository.NewCachedPosts(repository.NewShardedPosts(4, st), st)
	feeds := repository.NewMemoryFeeds(500, st)
	feed := service.New(service.Deps{
		Posts: posts, Feeds: feeds, IDs: idgen.New(1), Counters: repository.NewMemoryCounters(),
		Graph: repository.NewCachedGraph(repository.NewMemoryGraph(st), st),
	}, cfg)
	return &World{Feed: feed, Stats: st, Feeds: feeds}
}

// User returns the name of ordinary user number i.
func User(i int) domain.UserID { return domain.UserID(fmt.Sprintf("user%d", i)) }

// Celebrity returns the name of celebrity number i.
func Celebrity(i int) domain.UserID { return domain.UserID(fmt.Sprintf("star%d", i)) }

// Populate creates n users who each follow `friends` others and every one of
// the celebrities. The graph is the same for every strategy.
func Populate(w *World, n, friends, celebrities int) {
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range n {
		for _, j := range rng.Perm(n)[:friends] {
			if j != i {
				w.Feed.Graph.Follow(User(i), User(j))
			}
		}
		for c := range celebrities {
			w.Feed.Graph.Follow(User(i), Celebrity(c))
		}
	}
}
