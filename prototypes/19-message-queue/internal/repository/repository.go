// Package repository stores partitions, committed offsets and consumer results.
// Services see only these interfaces.
package repository

import "prototypes/19-message-queue/internal/domain"

// PartitionLog is the storage of one replica of one partition. FileLog (the
// real design) and MemoryLog (fast, loses everything on restart) implement it.
type PartitionLog interface {
	Append(recs []domain.Record) error // records already carry their offsets
	Read(offset uint64, max int) ([]domain.Record, error)
	TruncateTo(offset uint64) error // remove offset and everything after it
	StartOffset() uint64
	EndOffset() uint64 // offset the next record will get
	ApplyRetention(maxBytes int64) (removedSegments int)
	Segments() int
	Close()
}

// LogFactory opens the log of one replica.
type LogFactory func(broker int, topic string, partition int) (PartitionLog, error)

// OffsetRepository remembers how far each consumer group has read.
type OffsetRepository interface {
	Get(key string) uint64
	Put(key string, next uint64) error
}

// LedgerRepository stores a consumer's output. Save must be atomic.
type LedgerRepository interface {
	Load() (domain.Ledger, error)
	Save(domain.Ledger) error
}
