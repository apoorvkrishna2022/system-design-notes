// Package repository holds one interface per aggregate and its implementations.
package repository

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"prototypes/14-video-platform/internal/domain"
)

// BlobRepository stands for S3-like object storage: original uploads, temporary
// GOPs and transcoded output.
type BlobRepository interface {
	Put(key string, data []byte) error
	Get(key string) ([]byte, error)
}

// VideoRepository stands for the metadata database.
type VideoRepository interface {
	Create(title string, size int) domain.Video
	Get(id string) (domain.Video, bool)
	// Transition changes status only if it is still `from` (compare-and-set),
	// so two callers cannot both start processing the same video.
	Transition(id string, from, to domain.Status, errText string) bool
}

// SessionRepository stores resumable-upload progress. Two implementations show
// why it must be durable: Memory forgets everything on restart, Blob does not.
type SessionRepository interface {
	Create(s domain.UploadSession) error
	Get(id string) (domain.UploadSession, error)
	MarkChunk(id string, n int) error
}

// Files is a BlobRepository on a local directory.
type Files struct{ Dir string }

var errBadKey = errors.New("invalid blob key")

func (f Files) path(key string) (string, error) {
	if !filepath.IsLocal(filepath.FromSlash(key)) || strings.HasSuffix(key, "/") {
		return "", errBadKey // never let a key escape the directory
	}
	return filepath.Join(f.Dir, filepath.FromSlash(key)), nil
}

// Put writes a temp file then renames it, so readers never see half an object.
func (f Files) Put(key string, data []byte) error {
	p, err := f.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), p)
}

func (f Files) Get(key string) ([]byte, error) {
	p, err := f.path(key)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

type MemoryVideos struct {
	mu sync.Mutex
	m  map[string]domain.Video
}

func NewMemoryVideos() *MemoryVideos { return &MemoryVideos{m: map[string]domain.Video{}} }

func (r *MemoryVideos) Create(title string, size int) domain.Video {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := domain.Video{ID: "v" + strconv.Itoa(len(r.m)+1), Title: title, Size: size, Status: domain.Uploading}
	r.m[v.ID] = v
	return v
}

func (r *MemoryVideos) Get(id string) (domain.Video, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.m[id]
	return v, ok
}

func (r *MemoryVideos) Transition(id string, from, to domain.Status, errText string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.m[id]
	if !ok || v.Status != from {
		return false
	}
	v.Status, v.Error = to, errText
	r.m[id] = v
	return true
}

type MemorySessions struct {
	mu sync.Mutex
	m  map[string]domain.UploadSession
}

func NewMemorySessions() *MemorySessions {
	return &MemorySessions{m: map[string]domain.UploadSession{}}
}

func (r *MemorySessions) Create(s domain.UploadSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[s.ID] = s
	return nil
}

func (r *MemorySessions) Get(id string) (domain.UploadSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.m[id]
	if !ok {
		return s, domain.ErrNoSession
	}
	s.Have = slices.Clone(s.Have)
	return s, nil
}

func (r *MemorySessions) MarkChunk(id string, n int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.m[id]
	if !ok || n < 0 || n >= len(s.Have) {
		return domain.ErrNoSession
	}
	s.Have[n] = true
	return nil
}

// BlobSessions persists each session as JSON in blob storage.
type BlobSessions struct {
	Blobs BlobRepository
	mu    sync.Mutex // read-modify-write of a session must not interleave
}

func (r *BlobSessions) key(id string) string { return "uploads/" + id + "/session.json" }

func (r *BlobSessions) Create(s domain.UploadSession) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return r.Blobs.Put(r.key(s.ID), b)
}

func (r *BlobSessions) Get(id string) (domain.UploadSession, error) {
	var s domain.UploadSession
	b, err := r.Blobs.Get(r.key(id))
	if err != nil {
		return s, domain.ErrNoSession
	}
	return s, json.Unmarshal(b, &s)
}

func (r *BlobSessions) MarkChunk(id string, n int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, err := r.Get(id)
	if err != nil || n < 0 || n >= len(s.Have) {
		return domain.ErrNoSession
	}
	s.Have[n] = true
	return r.Create(s)
}
