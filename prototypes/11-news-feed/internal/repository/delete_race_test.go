package repository

import (
	"testing"
	"time"

	"prototypes/11-news-feed/internal/domain"
)

type pausedPosts struct {
	PostRepository
	read, resume chan struct{}
}

func (p *pausedPosts) Get(ids []domain.PostID) map[domain.PostID]domain.Post {
	out := p.PostRepository.Get(ids)
	close(p.read)
	<-p.resume
	return out
}

func TestDeleteDuringCacheFillStaysDeleted(t *testing.T) {
	st := &Stats{}
	db := &pausedPosts{PostRepository: NewShardedPosts(2, st), read: make(chan struct{}), resume: make(chan struct{})}
	c := NewCachedPosts(db, st)
	c.Save(domain.Post{ID: 1, Author: "a"})
	done, deleted := make(chan struct{}), make(chan struct{})
	go func() { c.Get([]domain.PostID{1}); close(done) }()
	<-db.read // the reader holds the old row but has not cached it yet
	go func() { c.Delete(1); close(deleted) }()
	select {
	case <-deleted:
	case <-time.After(50 * time.Millisecond): // Delete is waiting for the fill
	}
	close(db.resume)
	<-done
	<-deleted
	db.read = make(chan struct{})
	if _, ok := c.Get([]domain.PostID{1})[1]; ok {
		t.Fatal("deleted post is served from the content cache")
	}
}
