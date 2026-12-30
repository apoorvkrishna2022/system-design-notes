// Package repository stores input events, raw data and aggregated results.
// Services see only these interfaces.
package repository

import "prototypes/21-ad-click-aggregation/internal/domain"

// EventLog is the input message queue (Kafka): partitioned, and consumers
// re-read from any offset.
type EventLog interface {
	Partitions() int
	Append(partition int, c domain.Click)
	Read(partition, offset, max int) []domain.Click
}

// RawStore keeps every click for reconciliation and recalculation (object
// storage or Cassandra).
type RawStore interface {
	Append(c domain.Click) error
	Scan(func(domain.Click)) error
}

// AggregateStore is the aggregation database plus the consumer's offsets.
// AtomicStore commits them together; SplitStore does not.
type AggregateStore interface {
	// Commit adds the rows and remembers offset and state.
	Commit(cp domain.Checkpoint) error
	// Restore returns where a restarted aggregator has to continue.
	Restore(partition int) (offset int, state []byte)
	Get(k domain.Key) int64
	// Range visits every key with from <= minute < to.
	Range(from, to int64, fn func(k domain.Key, count int64))
}
