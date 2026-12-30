// Package repository holds every piece of stored state behind a small
// interface. The services depend on the interfaces, never on a concrete store.
package repository

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"prototypes/10-notification-system/internal/checksum"
	"prototypes/10-notification-system/internal/domain"
)

// NotificationLog is how the chapter's "no data loss" requirement is met.
//
// SaveAccepted must happen before the caller is told "accepted". MarkDone
// records the outcome. After a restart, Recover reports what is still owed.
type NotificationLog interface {
	SaveAccepted(eventID string, deliveries []domain.Delivery) error
	MarkDone(deliveryID string, status domain.Status) error
	Recover() Recovered
	Close() error
}

// Recovered is what replaying a log tells us.
type Recovered struct {
	Events  map[string]bool   // every accepted event id (rebuilds deduplication)
	Pending []domain.Delivery // accepted but never finished
	Done    int
	Corrupt int // damaged lines that were skipped
}

// MemoryLog is the BAD design kept for comparison: it remembers nothing across
// a restart, so whatever was queued at the moment of a crash is simply gone.
type MemoryLog struct{}

func (MemoryLog) SaveAccepted(string, []domain.Delivery) error { return nil }
func (MemoryLog) MarkDone(string, domain.Status) error         { return nil }
func (MemoryLog) Recover() Recovered                           { return Recovered{Events: map[string]bool{}} }
func (MemoryLog) Close() error                                 { return nil }

// FileLog is an append-only file (in production: a database table).
//
// Record format, one per line:  <crc32 in hex> <space> <json>
type FileLog struct {
	mu        sync.Mutex
	file      *os.File
	recovered Recovered
}

type record struct {
	Type       string            `json:"type"` // "accept" or "done"
	EventID    string            `json:"event_id,omitempty"`
	Deliveries []domain.Delivery `json:"deliveries,omitempty"`
	DeliveryID string            `json:"delivery_id,omitempty"`
	Status     domain.Status     `json:"status,omitempty"`
}

// OpenFileLog replays an existing file and then opens it for appending.
func OpenFileLog(path string) (*FileLog, error) {
	rec, err := replay(path)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	// If the last write was torn, start on a fresh line so that the next record
	// is not glued onto the damaged one.
	if data, _ := os.ReadFile(path); len(data) > 0 && data[len(data)-1] != '\n' {
		if _, err := f.WriteString("\n"); err != nil {
			return nil, err
		}
	}
	return &FileLog{file: f, recovered: rec}, nil
}

// SaveAccepted writes the record and waits for the disk (fsync).
func (l *FileLog) SaveAccepted(eventID string, ds []domain.Delivery) error {
	return l.append(record{Type: "accept", EventID: eventID, Deliveries: ds}, true)
}

// MarkDone is not fsynced: losing this record only causes a resend, which
// at-least-once delivery already allows.
func (l *FileLog) MarkDone(id string, status domain.Status) error {
	return l.append(record{Type: "done", DeliveryID: id, Status: status}, false)
}

// Recover returns what was found in the file when it was opened.
func (l *FileLog) Recover() Recovered { return l.recovered }

// Close closes the file.
func (l *FileLog) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.file.Close()
}

// append writes one record. With durable=true it also waits until the data is
// on disk; without that it may sit in the OS page cache and vanish with the
// power. fsync is by far the slowest step, so we pay it only where losing the
// record would lose a message. Production systems also batch many records per
// fsync ("group commit").
func (l *FileLog) append(r record, durable bool) error {
	payload, err := json.Marshal(r)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := fmt.Fprintf(l.file, "%08x %s\n", checksum.CRC32(payload), payload); err != nil {
		return err
	}
	if !durable {
		return nil
	}
	return l.file.Sync()
}

func replay(path string) (Recovered, error) {
	out := Recovered{Events: map[string]bool{}}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	defer f.Close()

	pending := map[string]domain.Delivery{}
	var order []string // keep the original order when re-enqueueing
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		sum, payload, ok := strings.Cut(sc.Text(), " ")
		want, err := strconv.ParseUint(sum, 16, 32)
		var r record
		if !ok || err != nil || uint32(want) != checksum.CRC32([]byte(payload)) ||
			json.Unmarshal([]byte(payload), &r) != nil {
			out.Corrupt++
			continue
		}
		switch r.Type {
		case "accept":
			out.Events[r.EventID] = true
			for _, d := range r.Deliveries {
				pending[d.ID] = d
				order = append(order, d.ID)
			}
		case "done":
			delete(pending, r.DeliveryID)
			out.Done++
		}
	}
	for _, id := range order {
		if d, ok := pending[id]; ok {
			out.Pending = append(out.Pending, d)
		}
	}
	return out, sc.Err()
}
