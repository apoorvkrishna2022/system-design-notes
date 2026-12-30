// Package repository holds the storage behind each aggregate: a small interface
// and its implementation.
package repository

import "prototypes/17-nearby-friends/internal/domain"

// FriendRepository is the user database (friendships are symmetric).
type FriendRepository interface {
	Add(a, b string) error
	Remove(a, b string)
	Of(user string) []string
}

// LocationRepository holds only the latest position of active users.
type LocationRepository interface {
	Set(user string, l domain.Loc)
	Get(user string) (domain.Loc, bool)
	Len() int
}

// HistoryRepository is the append-only record of every report.
type HistoryRepository interface {
	Append(user string, l domain.Loc) error
	For(user string) ([]domain.Loc, error)
}
