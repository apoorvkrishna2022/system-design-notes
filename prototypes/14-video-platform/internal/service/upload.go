// Package service is the business logic; it sees only repository interfaces.
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"prototypes/14-video-platform/internal/domain"
	"prototypes/14-video-platform/internal/repository"
)

// Uploads is a resumable, chunked upload. Chunks can arrive in any order and in
// parallel. The server remembers which arrived, so after a dropped connection
// the client asks "what is missing?" and sends only that.
type Uploads struct {
	Sessions repository.SessionRepository
	Blobs    repository.BlobRepository
}

const maxUploadSize = 1 << 30 // the chapter's 1 GB limit

func (u Uploads) Start(id string, size, chunkSize int) (domain.UploadSession, error) {
	if size <= 0 || size > maxUploadSize || chunkSize <= 0 {
		return domain.UploadSession{}, fmt.Errorf("%w: size must be 1..%d bytes", domain.ErrChunk, maxUploadSize)
	}
	s := domain.UploadSession{ID: id, Size: size, ChunkSize: chunkSize, Have: make([]bool, (size+chunkSize-1)/chunkSize)}
	return s, u.Sessions.Create(s)
}

func (u Uploads) Status(id string) (domain.UploadSession, error) { return u.Sessions.Get(id) }

func chunkKey(id string, n int) string { return fmt.Sprintf("uploads/%s/chunk-%d", id, n) }

// PutChunk is idempotent: sending a chunk twice is harmless. If sha is given,
// bytes damaged in transit are rejected.
func (u Uploads) PutChunk(id string, n int, data []byte, sha string) error {
	s, err := u.Sessions.Get(id)
	if err != nil {
		return err
	}
	if n < 0 || n >= len(s.Have) || len(data) != min(s.ChunkSize, s.Size-n*s.ChunkSize) {
		return fmt.Errorf("%w: wrong index or length", domain.ErrChunk)
	}
	if sum := sha256.Sum256(data); sha != "" && hex.EncodeToString(sum[:]) != sha {
		return fmt.Errorf("%w: checksum mismatch, send it again", domain.ErrChunk)
	}
	if err := u.Blobs.Put(chunkKey(id, n), data); err != nil {
		return err
	}
	return u.Sessions.MarkChunk(id, n) // mark only after the bytes are stored
}

// Assemble joins the chunks into the original file once all have arrived.
func (u Uploads) Assemble(id string) ([]byte, error) {
	s, err := u.Sessions.Get(id)
	if err != nil {
		return nil, err
	}
	if m := s.Missing(); len(m) > 0 {
		return nil, fmt.Errorf("%w: chunks %v still missing", domain.ErrChunk, m)
	}
	out := make([]byte, 0, s.Size)
	for i := range s.Have {
		b, err := u.Blobs.Get(chunkKey(id, i))
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}
