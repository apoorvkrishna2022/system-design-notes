package repository

import (
	"slices"

	"prototypes/19-message-queue/internal/domain"
)

// MemoryLog keeps a partition in a slice. It is simple and fast, and a restart
// loses everything, which is why real brokers use files. Retention here drops
// record by record, where FileLog drops whole segments.
type MemoryLog struct {
	start uint64
	recs  []domain.Record
}

func (l *MemoryLog) StartOffset() uint64 { return l.start }
func (l *MemoryLog) EndOffset() uint64   { return l.start + uint64(len(l.recs)) }
func (l *MemoryLog) Segments() int       { return 1 }
func (l *MemoryLog) Close()              {}

func (l *MemoryLog) Append(recs []domain.Record) error {
	l.recs = append(l.recs, recs...)
	return nil
}

func (l *MemoryLog) Read(offset uint64, max int) ([]domain.Record, error) {
	offset = min(l.EndOffset(), maxOf(offset, l.start))
	rest := l.recs[offset-l.start:]
	return slices.Clone(rest[:min(max, len(rest))]), nil
}

func (l *MemoryLog) TruncateTo(offset uint64) error {
	if offset < l.EndOffset() {
		l.recs = l.recs[:maxOf(offset, l.start)-l.start]
	}
	return nil
}

func (l *MemoryLog) ApplyRetention(maxBytes int64) int {
	var total int64
	for _, r := range l.recs {
		total += int64(len(r.Key) + len(r.Value))
	}
	removed := 0
	for total > maxBytes && len(l.recs) > 1 {
		total -= int64(len(l.recs[0].Key) + len(l.recs[0].Value))
		l.recs, l.start = l.recs[1:], l.start+1
		removed++
	}
	return removed
}

func maxOf(a, b uint64) uint64 { return max(a, b) }
