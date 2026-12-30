package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
)

// Claim is the ticket that travels instead of the payload.
type Claim struct {
	Key    string `json:"key"`
	Size   int    `json:"size"`
	SHA256 string `json:"sha256"`
}

var (
	ErrNotFound = errors.New("blob not found")
	ErrCorrupt  = errors.New("blob does not match its claim")
)

// BlobStore is the repository for payloads; it stands for S3 or Azure Blob.
type BlobStore interface {
	Put(data []byte, readers int) (Claim, error)
	Get(c Claim) ([]byte, error)
	Release(key string) // one reader is finished
}

type blob struct {
	data    []byte
	readers int
}

// MemoryStore deletes a blob after its last reader releases it.
type MemoryStore struct {
	mu    sync.Mutex
	blobs map[string]*blob
	next  int
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{blobs: map[string]*blob{}} }

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (s *MemoryStore) Put(data []byte, readers int) (Claim, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	key := fmt.Sprintf("blob-%d", s.next)
	s.blobs[key] = &blob{append([]byte(nil), data...), readers}
	return Claim{key, len(data), digest(data)}, nil
}

// Get verifies the checksum so a truncated or replaced object is noticed.
func (s *MemoryStore) Get(c Claim) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.blobs[c.Key]
	if !ok {
		return nil, ErrNotFound
	}
	if len(b.data) != c.Size || digest(b.data) != c.SHA256 {
		return nil, ErrCorrupt
	}
	return append([]byte(nil), b.data...), nil
}

func (s *MemoryStore) Release(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, ok := s.blobs[key]; ok {
		if b.readers--; b.readers <= 0 {
			delete(s.blobs, key)
		}
	}
}

func (s *MemoryStore) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.blobs)
}
