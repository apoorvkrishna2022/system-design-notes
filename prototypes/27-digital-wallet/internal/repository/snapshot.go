package repository

import (
	"encoding/json"
	"errors"
	"os"

	"prototypes/27-digital-wallet/internal/domain"
)

// SnapshotRepository stores a recent copy of the state to shorten replay.
type SnapshotRepository interface {
	Save(s *domain.State) error
	// Load returns an empty state when there is no snapshot.
	Load() (*domain.State, error)
}

// FileSnapshots stands for a blob in HDFS or S3.
type FileSnapshots struct{ Path string }

// NoSnapshots forces a full replay; the comparison case.
type NoSnapshots struct{}

var (
	_ SnapshotRepository = FileSnapshots{}
	_ SnapshotRepository = NoSnapshots{}
)

// Save writes a temp file and renames it into place, so a crash leaves either
// the old snapshot or the new one, never a mix.
func (f FileSnapshots) Save(s *domain.State) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp, err := os.Create(f.Path + ".tmp")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(b)
	if err := errors.Join(werr, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(f.Path+".tmp", f.Path)
}

// Load reads the snapshot.
func (f FileSnapshots) Load() (*domain.State, error) {
	s := domain.NewState()
	b, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(b, s)
}

// Save does nothing.
func (NoSnapshots) Save(*domain.State) error { return nil }

// Load returns an empty state.
func (NoSnapshots) Load() (*domain.State, error) { return domain.NewState(), nil }
