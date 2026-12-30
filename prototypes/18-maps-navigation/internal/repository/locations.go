package repository

import (
	"encoding/json"
	"os"
	"slices"
	"sync"

	"prototypes/18-maps-navigation/internal/domain"
)

// LocationRepository stands for the Cassandra table of the chapter: user_id is
// the partition key, timestamp the clustering key.
type LocationRepository interface {
	// Append stores the samples that are new and returns them.
	Append(user string, samples []domain.Sample) ([]domain.Sample, error)
	History(user string) []domain.Sample
}

// FileLocations keeps partitions sorted in memory and logs every write to disk.
type FileLocations struct {
	mu    sync.Mutex
	f     *os.File
	parts map[string][]domain.Sample
}

func OpenLocations(path string) (*FileLocations, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	return &FileLocations{f: f, parts: map[string][]domain.Sample{}}, nil
}

// Append is idempotent: (user, timestamp) is the primary key, so a batch that
// is retried after a lost acknowledgement does not create duplicates.
func (l *FileLocations) Append(user string, samples []domain.Sample) ([]domain.Sample, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var added []domain.Sample
	for _, s := range samples {
		p := l.parts[user]
		i, found := slices.BinarySearchFunc(p, s.TS, func(a domain.Sample, ts int64) int { return int(a.TS - ts) })
		if !found {
			l.parts[user] = slices.Insert(p, i, s)
			added = append(added, s)
		}
	}
	if len(added) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(map[string]any{"user": user, "samples": added})
	if err != nil {
		return nil, err
	}
	_, err = l.f.Write(append(b, '\n'))
	return added, err
}

func (l *FileLocations) History(user string) []domain.Sample {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.parts[user])
}

func (l *FileLocations) Close() error { return l.f.Close() }
