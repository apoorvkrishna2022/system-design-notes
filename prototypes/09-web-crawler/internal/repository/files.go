package repository

// File-backed repositories: page content and checkpoints.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"prototypes/09-web-crawler/internal/domain"
)

// ContentDir stores each page under the hash of its bytes (content-addressed,
// so storing the same bytes twice costs nothing).
type ContentDir struct {
	dir   string
	mu    sync.Mutex
	urls  []string
	bytes int
}

func NewContentDir(dir string) *ContentDir { return &ContentDir{dir: dir} }

func (c *ContentDir) Put(url string, body []byte) error {
	sum := sha256.Sum256(body)
	if err := os.WriteFile(filepath.Join(c.dir, hex.EncodeToString(sum[:])+".html"), body, 0o600); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.urls = append(c.urls, url)
	c.bytes += len(body)
	return nil
}

// Stored returns the URLs saved so far and their total size.
func (c *ContentDir) Stored() ([]string, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.urls), c.bytes
}

// CheckpointFile writes under a temporary name and renames. Rename is atomic,
// so a crash during the write leaves the previous checkpoint intact. It
// rewrites everything; a real crawler appends changes to a log.
type CheckpointFile string

func (p CheckpointFile) Save(s domain.Snapshot) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := string(p) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, string(p))
}

func (p CheckpointFile) Load() (s domain.Snapshot, err error) {
	b, err := os.ReadFile(string(p))
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}
