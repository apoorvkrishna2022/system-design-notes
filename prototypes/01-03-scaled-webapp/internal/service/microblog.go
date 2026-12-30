// Package service holds the business rules: log in, publish, read a timeline.
// It depends only on interfaces, so the same code runs on one database or on a
// sharded, replicated, cached deployment.
package service

import (
	"crypto/rand"
	"encoding/hex"
	"math"

	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/repository"
)

// TimelineCache is the cache-aside port (implemented by lru.Cache).
type TimelineCache interface {
	GetOrLoad(key string, load func() []domain.Post) []domain.Post
	Delete(key string)
}

// JobQueue accepts work to do later (implemented by queue.Queue).
type JobQueue interface{ Publish(body string) }

// Microblog is the application. Cache and Jobs are optional.
type Microblog struct {
	Posts    repository.PostRepository
	Sessions repository.SessionRepository
	Cache    TimelineCache // nil = no cache
	Jobs     JobQueue      // nil = process media inside the request
	// Thumbnail does the slow media work when there is no queue.
	Thumbnail func()
	// FillFromReplica is the bad setting shown in the demo: see Timeline.
	FillFromReplica bool
}

// NewID returns an unguessable identifier (crypto/rand: it is used for session
// tokens).
func NewID() string {
	b := make([]byte, 12)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Login is demo-only: there is no password.
func (m *Microblog) Login(user string) (token string) {
	token = NewID()
	m.Sessions.Put(token, user)
	return token
}

func (m *Microblog) Publish(token, text string, media bool) (lsn int, err error) {
	user, ok := m.Sessions.Get(token)
	if !ok {
		return 0, domain.ErrUnauthorized
	}
	if media && m.Jobs == nil && m.Thumbnail != nil {
		m.Thumbnail() // the user waits for it
	}
	p := domain.Post{ID: NewID(), User: user, Text: text}
	if lsn, err = m.Posts.Write(p); err != nil {
		return 0, err
	}
	if media && m.Jobs != nil {
		m.Jobs.Publish(p.ID) // only after the row is safely written
	}
	if m.Cache != nil {
		m.Cache.Delete(user)
	}
	return lsn, nil
}

func (m *Microblog) Timeline(token, user string, minLSN int) ([]domain.Post, error) {
	if _, ok := m.Sessions.Get(token); !ok {
		return nil, domain.ErrUnauthorized
	}
	if m.Cache == nil {
		return m.Posts.Read(user, 10, minLSN), nil
	}
	if !m.FillFromReplica {
		// Fill the cache from the primary. A lagging replica could hand us a
		// pre-write row, which would then stay cached for a whole TTL.
		minLSN = math.MaxInt
	}
	return m.Cache.GetOrLoad(user, func() []domain.Post { return m.Posts.Read(user, 10, minLSN) }), nil
}
