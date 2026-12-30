// Package repository defines how the services see storage, and implements it.
package repository

import "prototypes/23-email-service/internal/domain"

// MailRepository is email metadata, partitioned by user.
type MailRepository interface {
	// Add assigns an ID. It is idempotent on (user, direction, Message-Id):
	// SMTP delivers "at least once", so a retry must not create a second copy.
	Add(user string, e domain.Email) (stored domain.Email, duplicate bool, err error)
	Get(user, id string) (domain.Email, error)
	FindByMessageID(user, messageID string) (domain.Email, error)
	// List returns newest first. filter is "read", "unread" or "" for both.
	List(user, folder, filter string) ([]domain.Summary, error)
	Update(user, id string, change func(*domain.Email)) (domain.Email, error)
	Delete(user, id string) (domain.Email, error)
	Thread(user, threadID string) ([]domain.Email, error) // oldest first
}

// SearchRepository finds a user's emails containing every term.
type SearchRepository interface {
	Index(user string, e domain.Email) error
	Remove(user string, e domain.Email) error
	Lookup(user string, terms []string) ([]string, error) // IDs, newest first
}

// BlobRepository stores attachment bytes (S3).
type BlobRepository interface {
	Put(data []byte) (ref string, err error)
	Get(ref string) ([]byte, error)
}
