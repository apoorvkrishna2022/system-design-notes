// Package repository holds the stored state of the chat system behind small
// interfaces. The chapter argues for a key-value store for chat history: every
// query here is "one partition key, a range of sorted ids".
package repository

import "prototypes/12-chat-system/internal/domain"

// MessageRepository is the permanent history, keyed by (channel, message id).
type MessageRepository interface {
	// Append assigns the channel's next id. Sending the same (sender, client
	// id) again returns the stored message instead of creating another.
	Append(m domain.Message) (stored domain.Message, duplicate bool, err error)
	// History returns up to n messages with id below before (0 = newest),
	// oldest first.
	History(channel string, before uint64, n int) []domain.Message
}

// InboxRepository is each user's message sync queue.
type InboxRepository interface {
	// Add is idempotent for a (user, channel, message id).
	Add(user string, m domain.Message)
	// After returns up to n entries with Seq greater than seq.
	After(user string, seq uint64, n int) []domain.Entry
	LastSeq(user string) uint64
}

// CursorRepository remembers how far each DEVICE has got.
type CursorRepository interface {
	Save(user, device string, seq uint64)
	Load(user, device string) uint64
}

// SocialRepository knows rooms and friends.
type SocialRepository interface {
	CreateRoom(r domain.Room) error
	Room(id string) (domain.Room, bool)
	Friends(user string) []string
}
