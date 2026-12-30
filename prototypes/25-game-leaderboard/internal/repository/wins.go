package repository

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"

	"prototypes/25-game-leaderboard/internal/domain"
)

// WinRepository stands for the MySQL table of won matches.
type WinRepository interface {
	// Record stores the win unless its match id was seen; it assigns Seq.
	Record(w domain.Win) (stored domain.Win, fresh bool, err error)
	All() []domain.Win
}

// FileWins is an append-only log that survives a process restart.
type FileWins struct {
	mu   sync.Mutex
	f    *os.File
	wins []domain.Win
	seen map[string]domain.Win
}

func OpenWins(path string) (*FileWins, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	w := &FileWins{f: f, seen: map[string]domain.Win{}}
	good := int64(0)
	r := bufio.NewReader(f)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return nil, fmt.Errorf("replay: %w", err)
		}
		var win domain.Win
		// A line without its newline is half written, even if it parses.
		if err == io.EOF || json.Unmarshal(line, &win) != nil {
			break
		}
		good += int64(len(line))
		w.wins = append(w.wins, win)
		w.seen[win.MatchID] = win
	}
	if info, err := f.Stat(); err == nil && info.Size() > good {
		if err := f.Truncate(good); err != nil { // cut the torn tail
			return nil, err
		}
	}
	return w, nil
}

func (r *FileWins) Record(w domain.Win) (domain.Win, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.seen[w.MatchID]; ok {
		return old, false, nil
	}
	w.Seq = int64(len(r.wins) + 1)
	b, err := json.Marshal(w)
	if err != nil {
		return w, false, err
	}
	if _, err := r.f.Write(append(b, '\n')); err != nil {
		return w, false, err
	}
	// A real database fsyncs on commit; Sync per win is left to Close here.
	r.wins = append(r.wins, w)
	r.seen[w.MatchID] = w
	return w, true, nil
}

func (r *FileWins) All() []domain.Win {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]domain.Win(nil), r.wins...)
}

func (r *FileWins) Close() error {
	r.f.Sync()
	return r.f.Close()
}

// Users stands for the user profile table.
type UserRepository interface {
	Name(id string) string
}

type GeneratedUsers struct{}

func (GeneratedUsers) Name(id string) string { return "Player " + id }
