package txdb

import (
	"sync"
	"time"
)

// Change data capture. ChangeLog is the database's binlog (or a Kafka topic fed
// by Debezium): an append-only list that consumers read at their own offset.
// The application never writes the cache itself, so there is no "wrote the DB,
// crashed before updating the cache" gap; the price is that the cache lags.

type ChangeLog struct {
	mu      sync.Mutex
	cond    *sync.Cond
	entries []Change
}

// Change is one committed row.
type Change struct {
	Key string
	Val []byte
	At  time.Time // commit time
}

func NewChangeLog() *ChangeLog {
	l := &ChangeLog{}
	l.cond = sync.NewCond(&l.mu)
	return l
}

func (l *ChangeLog) Append(ws []write) {
	l.mu.Lock()
	for _, w := range ws {
		l.entries = append(l.entries, Change{w.Key, w.Val, time.Now()})
	}
	l.mu.Unlock()
	l.cond.Broadcast()
}

// Next blocks until there is an entry at offset.
func (l *ChangeLog) Next(offset int, stop func() bool) (Change, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for offset >= len(l.entries) {
		if stop() {
			return Change{}, false
		}
		l.cond.Wait()
	}
	return l.entries[offset], true
}

func (l *ChangeLog) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

// Wake re-checks every waiting reader's stop function.
func (l *ChangeLog) Wake() {
	l.mu.Lock() // holding the lock means readers are parked in Wait or will re-check
	defer l.mu.Unlock()
	l.cond.Broadcast()
}
