// Package repository is one node's storage as the service layer sees it. Two
// implementations: DurableStore (commit log + SSTables) and MemoryStore (a map,
// the naive choice that forgets everything on a crash).
package repository

import "prototypes/06-kv-store/internal/domain"

// ReplicaRepository is the storage of one running node.
type ReplicaRepository interface {
	Load(key string) ([]domain.Version, error)
	// Merge folds versions into what is stored. It is idempotent and
	// order-independent, so replication messages can repeat or reorder.
	Merge(key string, versions []domain.Version) error
	All() (map[string][]domain.Version, error)

	LoadHint(target, key string) ([]domain.Version, error)
	MergeHint(target, key string, versions []domain.Version) error
	Hints() ([]domain.Hint, error)
	DeleteHint(target, key string) error

	// NextSequence returns a number larger than any returned before and than
	// floor, and remembers it.
	NextSequence(floor uint64) (uint64, error)
	Close() // behaves like a crash: nothing is flushed
}

// Store creates the repository of each node: its "disk".
type Store interface {
	Open(node string) (ReplicaRepository, error)
	Destroy(node string) error // the disk is lost
	Durable() bool             // does data survive Close and Open?
	Close() error
}
