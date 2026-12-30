// Package repository is the persistence boundary of the autocomplete system.
package repository

import "prototypes/13-search-autocomplete/internal/domain"

// QueryLog is the append-only analytics log (stands for Kafka or log files in
// object storage). It is written on every search and read only by batch jobs.
type QueryLog interface {
	Append(e domain.LogEntry) error
	// Scan calls visit for every entry, oldest first.
	Scan(visit func(domain.LogEntry)) error
}

// TrieDB persists a built index so that a restarted server does not have to
// re-aggregate the logs. The chapter offers two shapes, both implemented here:
// a serialised trie (document store) and a prefix -> suggestions table
// (key-value store).
type TrieDB interface {
	Save(items []domain.Suggestion) (bytes int, err error)
	Load() ([]domain.Suggestion, error)
}
