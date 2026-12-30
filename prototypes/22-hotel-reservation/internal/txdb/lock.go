package txdb

import (
	"errors"
	"sync"
	"time"
)

// Row-level exclusive locks: what `SELECT ... FOR UPDATE` takes inside MySQL.

var (
	ErrDeadlock    = errors.New("deadlock detected: transaction chosen as victim")
	ErrLockTimeout = errors.New("lock wait timeout")
)

type rowLock struct {
	owner uint64      // transaction holding the lock
	queue []*lockWait // FIFO, so no transaction starves
}

type lockWait struct {
	tx      uint64
	granted chan struct{}
}

type LockManager struct {
	mu      sync.Mutex
	rows    map[string]*rowLock
	held    map[uint64][]string // tx -> keys it owns
	waiting map[uint64]string   // tx -> the one key it is blocked on
	Timeout time.Duration

	Waits     int // how many times somebody had to queue
	Deadlocks int
}

func NewLockManager() *LockManager {
	return &LockManager{
		rows:    map[string]*rowLock{},
		held:    map[uint64][]string{},
		waiting: map[uint64]string{},
		Timeout: 2 * time.Second,
	}
}

// Acquire blocks until tx owns key.
func (lm *LockManager) Acquire(tx uint64, key string) error {
	lm.mu.Lock()
	l := lm.rows[key]
	if l == nil {
		l = &rowLock{}
		lm.rows[key] = l
	}
	if l.owner == tx { // re-entrant
		lm.mu.Unlock()
		return nil
	}
	if l.owner == 0 {
		lm.grant(l, key, tx)
		lm.mu.Unlock()
		return nil
	}
	if lm.wouldDeadlock(tx, l.owner) {
		lm.Deadlocks++
		lm.mu.Unlock()
		return ErrDeadlock
	}
	w := &lockWait{tx: tx, granted: make(chan struct{})}
	l.queue = append(l.queue, w)
	lm.waiting[tx] = key
	lm.Waits++
	lm.mu.Unlock()

	timer := time.NewTimer(lm.Timeout)
	defer timer.Stop()
	select {
	case <-w.granted:
		return nil
	case <-timer.C:
	}
	lm.mu.Lock()
	defer lm.mu.Unlock()
	for i, q := range l.queue {
		if q == w {
			l.queue = append(l.queue[:i], l.queue[i+1:]...)
			delete(lm.waiting, tx)
			return ErrLockTimeout
		}
	}
	return nil // granted while the timer was firing
}

func (lm *LockManager) grant(l *rowLock, key string, tx uint64) {
	l.owner = tx
	lm.held[tx] = append(lm.held[tx], key)
}

// wouldDeadlock walks the wait-for graph: tx wants a lock held by owner; if
// owner is itself waiting for a lock whose holder is waiting ... and the chain
// leads back to tx, nobody in the cycle can ever progress. A transaction waits
// for at most one exclusive lock, so the "graph" is a simple chain to follow.
func (lm *LockManager) wouldDeadlock(tx, owner uint64) bool {
	for hops := 0; hops <= len(lm.waiting); hops++ {
		if owner == tx {
			return true
		}
		key, blocked := lm.waiting[owner]
		if !blocked {
			return false
		}
		owner = lm.rows[key].owner
	}
	return false
}

// Stats returns how often a transaction had to queue, and deadlocks found.
func (lm *LockManager) Stats() (waits, deadlocks int) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	return lm.Waits, lm.Deadlocks
}

// ReleaseAll drops every lock of tx at commit/rollback ("strict two-phase
// locking": no lock is released before the outcome is decided, otherwise others
// could act on data that is later rolled back).
func (lm *LockManager) ReleaseAll(tx uint64) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	for _, key := range lm.held[tx] {
		l := lm.rows[key]
		l.owner = 0
		if len(l.queue) > 0 {
			next := l.queue[0]
			l.queue = l.queue[1:]
			delete(lm.waiting, next.tx)
			lm.grant(l, key, next.tx)
			close(next.granted)
		}
	}
	delete(lm.held, tx)
}
