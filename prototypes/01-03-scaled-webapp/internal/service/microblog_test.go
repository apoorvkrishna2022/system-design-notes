package service

import (
	"testing"
	"time"

	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/lru"
	"prototypes/01-03-scaled-webapp/internal/machine"
	"prototypes/01-03-scaled-webapp/internal/repository"
)

func TestPublishInvalidatesCachedTimeline(t *testing.T) {
	db, err := repository.NewDB("d", machine.New(4), "")
	if err != nil {
		t.Fatal(err)
	}
	m := &Microblog{Posts: db, Sessions: &repository.Sessions{}, Cache: lru.New[[]domain.Post](10, time.Hour)}
	token := m.Login("ann")
	if posts, err := m.Timeline(token, "ann", 0); err != nil || len(posts) != 0 {
		t.Fatal(posts, err) // this caches the empty timeline
	}
	if _, err := m.Publish(token, "hi", false); err != nil {
		t.Fatal(err)
	}
	if posts, err := m.Timeline(token, "ann", 0); err != nil || len(posts) != 1 {
		t.Fatal("stale timeline after publish:", posts, err)
	}
}
