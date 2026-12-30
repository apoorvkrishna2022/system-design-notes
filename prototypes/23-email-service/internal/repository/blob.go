package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
)

// FileBlobs is a content-addressed store: the key is the SHA-256 of the bytes, so
// one file sent to many people is stored once (the chapter's de-duplication) and
// corruption is detectable. Deleting would need reference counts (not done).
type FileBlobs struct {
	dir               string
	mu                sync.Mutex
	logical, physical int
}

func OpenFileBlobs(dir string) (*FileBlobs, error) {
	return &FileBlobs{dir: dir}, os.MkdirAll(dir, 0o700)
}

func (b *FileBlobs) Put(data []byte) (string, error) {
	sum := sha256.Sum256(data)
	ref := hex.EncodeToString(sum[:])
	b.mu.Lock()
	defer b.mu.Unlock()
	b.logical += len(data)
	path := filepath.Join(b.dir, ref)
	if _, err := os.Stat(path); err == nil {
		return ref, nil
	}
	b.physical += len(data)
	return ref, os.WriteFile(path, data, 0o600)
}

func (b *FileBlobs) Get(ref string) ([]byte, error) {
	return os.ReadFile(filepath.Join(b.dir, filepath.Base(ref)))
}

// Stats returns bytes attached by users and bytes actually written.
func (b *FileBlobs) Stats() (logical, physical int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.logical, b.physical
}
