package repository

import (
	"encoding/json"
	"strings"
	"sync"
	"time"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/txdb"
)

// Cache is where "available rooms" entries live (Redis).
type Cache interface {
	Get(key string) (int, bool)
	Put(key string, val int)
}

// CacheSyncer tails the change log and refreshes "available rooms" entries.
type CacheSyncer struct {
	mu      sync.Mutex
	offset  int
	stopped bool
	log     *txdb.ChangeLog
	done    chan struct{}
}

func StartCacheSyncer(log *txdb.ChangeLog, cache Cache, lag time.Duration) *CacheSyncer {
	s := &CacheSyncer{log: log, done: make(chan struct{})}
	stop := func() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.stopped }
	go func() {
		defer close(s.done)
		for i := 0; ; i++ {
			w, ok := log.Next(i, stop)
			if !ok {
				return
			}
			var inv domain.Inventory
			if strings.HasPrefix(w.Key, "inv/") && json.Unmarshal(w.Val, &inv) == nil {
				time.Sleep(time.Until(w.At.Add(lag))) // arrives lag after commit
				cache.Put(w.Key, inv.Available())
			}
			s.mu.Lock()
			s.offset = i + 1
			s.mu.Unlock()
		}
	}()
	return s
}

// CatchUp waits until every change committed so far has reached the cache.
func (s *CacheSyncer) CatchUp() {
	target := s.log.Len()
	for {
		s.mu.Lock()
		off := s.offset
		s.mu.Unlock()
		if off >= target {
			return
		}
		time.Sleep(time.Millisecond)
	}
}

func (s *CacheSyncer) Stop() {
	s.mu.Lock()
	s.stopped = true
	s.mu.Unlock()
	s.log.Wake()
	<-s.done
}
