package repository

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"prototypes/15-file-sync/internal/domain"
)

// BlockRepository stands for cloud storage (S3) with a cheaper cold tier
// (Glacier). Keys are "account/blockhash"; values are opaque ciphertext.
type BlockRepository interface {
	Put(key string, data []byte) error
	Get(key string) ([]byte, error)
	Has(key string) bool
	Keys() ([]string, error)
	Delete(key string) error
	Cool(key string) error // move from hot to cold storage
	Stats() (hotBlocks, hotBytes, coldBlocks, coldBytes int)
}

// Tiered keeps blocks as files under dir/hot and dir/cold.
type Tiered struct{ Dir string }

func (t Tiered) path(tier, key string) (string, error) {
	if !filepath.IsLocal(filepath.FromSlash(key)) {
		return "", domain.ErrForbidden
	}
	return filepath.Join(t.Dir, tier, filepath.FromSlash(key)), nil
}

func (t Tiered) find(key string) (string, bool) {
	for _, tier := range []string{"hot", "cold"} {
		if p, err := t.path(tier, key); err == nil {
			if _, err := os.Stat(p); err == nil {
				return p, true
			}
		}
	}
	return "", false
}

func (t Tiered) Put(key string, data []byte) error {
	p, err := t.path("hot", key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return err
	}
	return os.Rename(f.Name(), p) // atomic: no half-written blocks
}

func (t Tiered) Has(key string) bool { _, ok := t.find(key); return ok }

func (t Tiered) Get(key string) ([]byte, error) {
	p, ok := t.find(key)
	if !ok {
		return nil, domain.ErrNotFound
	}
	return os.ReadFile(p)
}

func (t Tiered) Delete(key string) error {
	if p, ok := t.find(key); ok {
		return os.Remove(p)
	}
	return nil
}

func (t Tiered) Cool(key string) error {
	from, err := t.path("hot", key)
	if err != nil {
		return err
	}
	to, _ := t.path("cold", key)
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	return os.Rename(from, to)
}

func (t Tiered) walk(tier string, f func(key string, size int)) error {
	root := filepath.Join(t.Dir, tier)
	if _, err := os.Stat(root); err != nil {
		return nil // tier not used yet
	}
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		f(filepath.ToSlash(rel), int(info.Size()))
		return nil
	})
}

func (t Tiered) Keys() (keys []string, err error) {
	for _, tier := range []string{"hot", "cold"} {
		if err := t.walk(tier, func(k string, _ int) { keys = append(keys, k) }); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

func (t Tiered) Stats() (hn, hb, cn, cb int) {
	t.walk("hot", func(_ string, s int) { hn++; hb += s })
	t.walk("cold", func(_ string, s int) { cn++; cb += s })
	return
}
