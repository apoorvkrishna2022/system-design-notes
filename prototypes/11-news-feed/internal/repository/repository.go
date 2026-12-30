// Package repository holds all stored state behind small interfaces. Each
// in-memory implementation counts the "network round trips" a real database or
// cache would need, so that the demo can compare strategies honestly.
package repository

import (
	"sync/atomic"

	"prototypes/11-news-feed/internal/domain"
)

// Stats counts simulated round trips.
type Stats struct {
	DBReads, DBWrites, CacheReads, CacheWrites atomic.Int64
}

// PostRepository is the post database.
type PostRepository interface {
	Save(domain.Post)
	// Get returns the posts that exist, in one batch.
	Get(ids []domain.PostID) map[domain.PostID]domain.Post
	// RecentByAuthor returns up to n post ids, newest first.
	RecentByAuthor(author domain.UserID, n int) []domain.PostID
	Delete(domain.PostID)
}

// GraphRepository is the social graph (a graph database in production).
type GraphRepository interface {
	Follow(follower, followee domain.UserID)
	Followers(u domain.UserID) []domain.UserID
	Following(u domain.UserID) []domain.UserID
	FollowerCount(u domain.UserID) int
	Mute(u, muted domain.UserID)
	Muted(u domain.UserID) map[domain.UserID]bool
}

// FeedRepository is the news feed cache: user -> post ids only, newest first.
type FeedRepository interface {
	// Create starts an empty feed; false if it already exists.
	Create(u domain.UserID) bool
	// Insert adds an id to an EXISTING feed. It is a no-op for users with no
	// feed (inactive users), and inserting twice is harmless.
	Insert(u domain.UserID, id domain.PostID) bool
	// Before returns up to n ids older than cursor (0 = newest).
	Before(u domain.UserID, cursor domain.PostID, n int) (ids []domain.PostID, exists bool)
	Drop(u domain.UserID)
	Entries() int
}

// CounterRepository counts likes and remembers who liked (action + counter).
type CounterRepository interface {
	// Like records u's like once and returns the new count.
	Like(id domain.PostID, u domain.UserID) int
	Likes(id domain.PostID) int
	Liked(id domain.PostID, u domain.UserID) bool
}
