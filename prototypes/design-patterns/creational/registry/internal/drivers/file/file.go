// Package file is a second driver: one file per key.
package file

import (
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"prototypes/design-patterns/creational/registry/internal/storage"
)

type store struct{ dir string }

func init() {
	storage.Register("file", func(dir string) (storage.Store, error) {
		if dir == "" {
			return nil, errors.New("file: directory required")
		}
		return store{dir}, os.MkdirAll(dir, 0o700)
	})
}

// path hex-encodes the key so that "../x" cannot escape the directory.
func (s store) path(k string) string { return filepath.Join(s.dir, "k"+hex.EncodeToString([]byte(k))) }

func (s store) Put(k, v string) error { return os.WriteFile(s.path(k), []byte(v), 0o600) }

func (s store) Get(k string) (string, error) {
	b, err := os.ReadFile(s.path(k))
	return string(b), err
}
