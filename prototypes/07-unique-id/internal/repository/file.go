package repository

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

// FileHighWater stores the mark in a local file, so it survives restarts.
type FileHighWater struct{ path string }

// NewFileHighWater uses the file at path.
func NewFileHighWater(path string) FileHighWater { return FileHighWater{path} }

// Load returns 0 if the file does not exist yet.
func (f FileHighWater) Load() (int64, error) {
	b, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
}

// Save writes to a temp file, forces it to disk, then renames over the old
// file, so a crash leaves either the old or the new contents.
func (f FileHighWater) Save(mark int64) error {
	tmp := f.path + ".tmp"
	file, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err = file.WriteString(strconv.FormatInt(mark, 10)); err == nil {
		err = file.Sync()
	}
	if cerr := file.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}
