package repository

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"

	"prototypes/15-file-sync/internal/domain"
)

// Journaled makes Memory durable with a write-ahead log: every accepted
// mutation is appended to a file, and replaying the file rebuilds the state.
// Reads are served by the embedded Memory.
type Journaled struct {
	*Memory
	mu  sync.Mutex // keeps log order identical to apply order
	log *os.File
}

type record struct {
	Op    string
	Ref   domain.Ref
	Base  int            `json:",omitempty"`
	V     domain.Version `json:",omitempty"`
	User  string         `json:",omitempty"`
	Write bool           `json:",omitempty"`
	Keep  int            `json:",omitempty"`
}

func OpenJournaled(path string) (*Journaled, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	j := &Journaled{Memory: NewMemory(), log: f}
	r := bufio.NewReader(f)
	good := int64(0)
	for {
		line, err := r.ReadBytes('\n')
		var rec record
		if err != nil || json.Unmarshal(line, &rec) != nil {
			if err != nil && !errors.Is(err, io.EOF) {
				return nil, err
			}
			break // torn last write from a crash: ignore it
		}
		good += int64(len(line))
		switch rec.Op {
		case "append":
			j.Memory.Append(rec.Ref, rec.Base, rec.V)
		case "grant":
			j.Memory.Grant(rec.Ref, rec.User, rec.Write)
		case "prune":
			j.Memory.Prune(rec.Ref, rec.Keep)
		}
	}
	if err := f.Truncate(good); err != nil {
		return nil, err
	}
	_, err = f.Seek(good, io.SeekStart)
	return j, err
}

func (j *Journaled) write(r record) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	// Production would fsync here before acknowledging.
	_, err = j.log.Write(append(b, '\n'))
	return err
}

func (j *Journaled) Append(ref domain.Ref, base int, v domain.Version) (domain.Version, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	out, err := j.Memory.Append(ref, base, v)
	if err != nil {
		return out, err
	}
	return out, j.write(record{Op: "append", Ref: ref, Base: base, V: v})
}

func (j *Journaled) Grant(ref domain.Ref, user string, write bool) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.Memory.Grant(ref, user, write); err != nil {
		return err
	}
	return j.write(record{Op: "grant", Ref: ref, User: user, Write: write})
}

func (j *Journaled) Prune(ref domain.Ref, keep int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Memory.Prune(ref, keep)
	j.write(record{Op: "prune", Ref: ref, Keep: keep})
}

func (j *Journaled) Close() error { return j.log.Close() }
