package repository

import (
	"encoding/json"
	"maps"
	"sync"

	"prototypes/21-ad-click-aggregation/internal/commitlog"
	"prototypes/21-ad-click-aggregation/internal/domain"
)

type position struct {
	offset int
	state  []byte
}

// tables is the queryable view rebuilt from the commit log.
type tables struct {
	mu        sync.RWMutex
	counts    map[domain.Key]int64
	positions map[int]position
}

func newTables() tables {
	return tables{counts: map[domain.Key]int64{}, positions: map[int]position{}}
}

func (t *tables) addRows(rows []domain.Row) {
	for _, r := range rows {
		t.counts[r.Key] += r.Delta
	}
}

func (t *tables) setPosition(cp domain.Checkpoint) {
	t.positions[cp.Partition] = position{cp.Offset, cp.State}
}

func (t *tables) Restore(partition int) (int, []byte) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	p := t.positions[partition]
	return p.offset, p.state
}

func (t *tables) Get(k domain.Key) int64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.counts[k]
}

func (t *tables) Range(from, to int64, fn func(domain.Key, int64)) {
	t.mu.RLock()
	snapshot := maps.Clone(t.counts)
	t.mu.RUnlock()
	for k, v := range snapshot {
		if k.Minute >= from && k.Minute < to {
			fn(k, v)
		}
	}
}

// AtomicStore writes offset, state and results as ONE commit-log record: all
// of it becomes visible or none of it does. This is what a transaction between
// the output queue and the offset store achieves in the chapter.
type AtomicStore struct {
	tables
	log       *commitlog.Log
	CrashNext bool // fault injection: die halfway through the next commit
}

func OpenAtomicStore(path string) (*AtomicStore, error) {
	s := &AtomicStore{tables: newTables()}
	var err error
	s.log, err = commitlog.Open(path, func(p []byte) error {
		var cp domain.Checkpoint
		if err := json.Unmarshal(p, &cp); err != nil {
			return err
		}
		s.addRows(cp.Rows)
		s.setPosition(cp)
		return nil
	})
	return s, err
}

func (s *AtomicStore) Commit(cp domain.Checkpoint) error {
	b, err := json.Marshal(cp)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.CrashNext {
		s.CrashNext = false
		if err := s.log.AppendTorn(b); err != nil {
			return err
		}
		return domain.ErrCrash
	}
	if err := s.log.Append(b); err != nil {
		return err
	}
	s.addRows(cp.Rows)
	s.setPosition(cp)
	return nil
}

func (s *AtomicStore) Close() error { return s.log.Close() }

// SplitStore is the BROKEN design: results and offset are saved in two steps,
// and a crash between them leaves them disagreeing.
type SplitStore struct {
	tables
	OffsetFirst bool
	CrashNext   bool
}

func NewSplitStore(offsetFirst bool) *SplitStore {
	return &SplitStore{tables: newTables(), OffsetFirst: offsetFirst}
}

func (s *SplitStore) Commit(cp domain.Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	steps := []func(){func() { s.addRows(cp.Rows) }, func() { s.setPosition(cp) }}
	if s.OffsetFirst {
		steps[0], steps[1] = steps[1], steps[0]
	}
	steps[0]()
	if s.CrashNext {
		s.CrashNext = false
		return domain.ErrCrash
	}
	steps[1]()
	return nil
}
