package repository

// The event log is the only data that must never be lost; balances, snapshots
// and read models are all rebuilt from it. It is append-only (sequential writes
// are what disks do fastest). Each record is [length][CRC32][JSON]; a torn
// record at the end is detected and cut off.
//
// fsync is the expensive part. Group commit writes many events and syncs once.

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"

	"prototypes/27-digital-wallet/internal/crc"
	"prototypes/27-digital-wallet/internal/domain"
)

// EventRepository is an ordered, append-only store of events. Callers serialize
// access (the ledger service is its single writer).
type EventRepository interface {
	Append(batch ...domain.Event) error
	All() []domain.Event
}

// FileEventLog keeps events on disk plus in memory (the chapter's mmap idea:
// recent events are served from memory, not disk).
type FileEventLog struct {
	f      *os.File
	events []domain.Event
}

var _ EventRepository = (*FileEventLog)(nil)

// OpenFileEventLog loads all intact events.
func OpenFileEventLog(path string) (*FileEventLog, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	l := &FileEventLog{f: f}
	var good int64
	var head [8]byte
	for {
		if _, err := io.ReadFull(f, head[:]); err != nil {
			break
		}
		n := binary.LittleEndian.Uint32(head[:4])
		if n > 1<<16 {
			break
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(f, body); err != nil || crc.Sum(body) != binary.LittleEndian.Uint32(head[4:]) {
			break
		}
		var e domain.Event
		if err := json.Unmarshal(body, &e); err != nil {
			return nil, errors.Join(err, f.Close())
		}
		l.events = append(l.events, e)
		good += 8 + int64(n)
	}
	if err := f.Truncate(good); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	if _, err := f.Seek(good, io.SeekStart); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return l, nil
}

// Append writes a batch and fsyncs once.
func (l *FileEventLog) Append(batch ...domain.Event) error {
	var buf []byte
	for _, e := range batch {
		body, err := json.Marshal(e)
		if err != nil {
			return err
		}
		buf = binary.LittleEndian.AppendUint32(buf, uint32(len(body)))
		buf = binary.LittleEndian.AppendUint32(buf, crc.Sum(body))
		buf = append(buf, body...)
	}
	if _, err := l.f.Write(buf); err != nil {
		return err
	}
	if err := l.f.Sync(); err != nil {
		return err
	}
	l.events = append(l.events, batch...)
	return nil
}

// All returns the events in order. The slice must not be modified.
func (l *FileEventLog) All() []domain.Event { return slices.Clip(l.events) }

// Close closes the file.
func (l *FileEventLog) Close() error { return l.f.Close() }
