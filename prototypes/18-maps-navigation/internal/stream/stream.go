// Package stream is a tiny stand-in for Kafka: an append-only log that each
// consumer group reads at its own pace by remembering an offset.
package stream

import "sync"

type Log[T any] struct {
	mu      sync.Mutex
	entries []T
	offsets map[string]int
}

func NewLog[T any]() *Log[T] { return &Log[T]{offsets: map[string]int{}} }

func (l *Log[T]) Append(v T) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, v)
}

// Poll returns everything the group has not consumed yet and commits it.
func (l *Log[T]) Poll(group string) []T {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := append([]T(nil), l.entries[l.offsets[group]:]...)
	l.offsets[group] = len(l.entries)
	return out
}
