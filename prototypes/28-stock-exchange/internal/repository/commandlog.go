package repository

import (
	"errors"
	"os"
	"slices"

	"prototypes/28-stock-exchange/internal/domain"
)

// CommandLog is the sequenced input stream. It is the only thing that has to be
// durable: every other piece of state is a pure function of it.
type CommandLog interface {
	Append(c domain.Command) error
	// From returns the commands with Seq >= seq, in order.
	From(seq uint64) []domain.Command
	Close() error
}

// MemoryLog is not durable; it isolates the cost of the logic itself.
type MemoryLog struct{ cmds []domain.Command }

var (
	_ CommandLog = (*MemoryLog)(nil)
	_ CommandLog = (*FsyncLog)(nil)
)

// Append stores the command.
func (m *MemoryLog) Append(c domain.Command) error { m.cmds = append(m.cmds, c); return nil }

// From assumes sequence numbers 1, 2, 3, ...
func (m *MemoryLog) From(seq uint64) []domain.Command {
	i := min(int(max(seq, 1)-1), len(m.cmds))
	return slices.Clip(m.cmds[i:])
}

// Close does nothing.
func (m *MemoryLog) Close() error { return nil }

// FsyncLog forces every command to the disk before returning: safe against
// power loss, and far too slow for a matching engine.
type FsyncLog struct {
	MemoryLog
	f *os.File
}

// OpenFsyncLog creates a fresh log file.
func OpenFsyncLog(path string) (*FsyncLog, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &FsyncLog{f: f}, nil
}

// Append writes and syncs.
func (l *FsyncLog) Append(c domain.Command) error {
	var rec [recordSize]byte
	encode(rec[:], c)
	_, werr := l.f.Write(rec[:])
	if err := errors.Join(werr, l.f.Sync()); err != nil {
		return err
	}
	return l.MemoryLog.Append(c)
}

// Close closes the file.
func (l *FsyncLog) Close() error { return l.f.Close() }
