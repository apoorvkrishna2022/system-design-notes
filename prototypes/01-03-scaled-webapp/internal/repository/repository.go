// Package repository hides where data lives. Every deployment stage in the
// demo swaps one PostRepository implementation for another; the service layer
// does not change.
package repository

import "prototypes/01-03-scaled-webapp/internal/domain"

// PostRepository stores posts.
//
//	*DB       one server
//	*Cluster  primary + read replicas
//	*Sharded  users split over several repositories
type PostRepository interface {
	Write(domain.Post) (lsn int, err error)
	// Read returns a user's newest posts. minLSN > 0 asks for a copy at least
	// that fresh (read-your-own-writes).
	Read(user string, limit, minLSN int) []domain.Post
}

// SessionRepository maps a session token to a user.
type SessionRepository interface {
	Put(token, user string)
	Get(token string) (user string, ok bool)
}

var (
	_ PostRepository    = (*DB)(nil)
	_ PostRepository    = (*Cluster)(nil)
	_ PostRepository    = (*Sharded)(nil)
	_ SessionRepository = (*Sessions)(nil)
)
