package repository

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"slices"
	"sync"

	"prototypes/21-ad-click-aggregation/internal/domain"
)

// MemoryEventLog is a partitioned append-only log. The chapter 19 prototype
// shows what is inside a real one.
type MemoryEventLog struct {
	mu    sync.RWMutex
	parts [][]domain.Click
}

func NewMemoryEventLog(partitions int) *MemoryEventLog {
	return &MemoryEventLog{parts: make([][]domain.Click, partitions)}
}

func (l *MemoryEventLog) Partitions() int { return len(l.parts) }

func (l *MemoryEventLog) Append(p int, c domain.Click) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.parts[p] = append(l.parts[p], c)
}

func (l *MemoryEventLog) Read(p, offset, max int) []domain.Click {
	l.mu.RLock()
	defer l.mu.RUnlock()
	part := l.parts[p]
	offset = min(offset, len(part))
	return slices.Clone(part[offset:min(offset+max, len(part))])
}

// FileRawStore appends one JSON line per click.
type FileRawStore struct {
	mu   sync.Mutex
	path string
	f    *os.File
	w    *bufio.Writer
}

func OpenFileRawStore(path string) (*FileRawStore, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &FileRawStore{path: path, f: f, w: bufio.NewWriter(f)}, nil
}

func (s *FileRawStore) Append(c domain.Click) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return json.NewEncoder(s.w).Encode(c)
}

func (s *FileRawStore) Scan(fn func(domain.Click)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.w.Flush(); err != nil {
		return err
	}
	f, err := os.Open(s.path)
	if err != nil {
		return err
	}
	defer f.Close()
	for dec := json.NewDecoder(f); ; {
		var c domain.Click
		if err := dec.Decode(&c); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		fn(c)
	}
}

func (s *FileRawStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.w.Flush(); err != nil {
		return err
	}
	return s.f.Close()
}
