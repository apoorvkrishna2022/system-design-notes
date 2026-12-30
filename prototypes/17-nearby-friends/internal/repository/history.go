package repository

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"

	"prototypes/17-nearby-friends/internal/domain"
)

// FileHistory stands for the location history table (Cassandra): write-heavy,
// append-only, partitioned by user_id and ordered by time. Here it is one
// JSON-lines file, so it survives a restart.
type FileHistory struct {
	mu   sync.Mutex
	path string
	f    *os.File
}

type histRow struct {
	User string `json:"user"`
	domain.Loc
}

func OpenHistory(path string) (*FileHistory, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	return &FileHistory{path: path, f: f}, nil
}

func (h *FileHistory) Append(user string, l domain.Loc) error {
	b, _ := json.Marshal(histRow{user, l})
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := h.f.Write(append(b, '\n'))
	return err
}

// For reads one user's partition (a scan here; an index seek in Cassandra).
func (h *FileHistory) For(user string) ([]domain.Loc, error) {
	f, err := os.Open(h.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []domain.Loc
	for s := bufio.NewScanner(f); s.Scan(); {
		var r histRow
		if json.Unmarshal(s.Bytes(), &r) == nil && r.User == user {
			out = append(out, r.Loc)
		}
	}
	return out, nil
}

func (h *FileHistory) Close() error { return h.f.Close() }
