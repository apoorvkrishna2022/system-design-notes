// Package repository holds the crawler's state behind small interfaces. The
// service never knows which implementation it has.
package repository

import (
	"context"
	"time"

	"prototypes/09-web-crawler/internal/domain"
)

// Frontier is the queue of URLs still to crawl. Two implementations: Mercator
// (polite, prioritised) and FIFO (the naive design).
type Frontier interface {
	Add(t domain.Task)
	// Next blocks until a task may be crawled. It returns false when the crawl
	// is finished or ctx is cancelled.
	Next(ctx context.Context) (domain.Task, bool)
	// Done reports a task finished; its host may be hit again after delay.
	Done(t domain.Task, delay time.Duration)
	// Pending lists every unfinished task, including those being worked on.
	Pending() []domain.Task
}

// SeenSet answers "URL seen?". Two implementations: exact and bloom.
type SeenSet interface {
	Contains(url string) bool
	Add(url string)
	Export() ([]byte, error)
	Import(data []byte) error
}

// FingerprintRepository answers "content seen?".
type FingerprintRepository interface {
	HasExact(sum [32]byte) bool
	HasNear(fp uint64, maxDistance int) bool
	AddExact(sum [32]byte)
	AddNear(fp uint64)
	All() (sums [][32]byte, fps []uint64)
}

// ContentRepository stores downloaded pages (stands for S3 or HDFS).
type ContentRepository interface {
	Put(url string, body []byte) error
}

// CheckpointRepository persists crawl progress.
type CheckpointRepository interface {
	Save(s domain.Snapshot) error
	Load() (domain.Snapshot, error)
}
