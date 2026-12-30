//go:build unix

package repository

// MmapLog maps the log file into memory: appending is a memory copy, with no
// system call per command. The kernel writes dirty pages back later, so data
// survives a process crash but NOT a power cut; real exchanges cover that with
// replicas. Put the file in /dev/shm on Linux and it is pure shared memory.

import (
	"errors"
	"os"
	"syscall"

	"prototypes/28-stock-exchange/internal/domain"
)

// MmapLog is a fixed-capacity, append-only command log.
type MmapLog struct {
	data []byte
	n    int // records written
}

var _ CommandLog = (*MmapLog)(nil)

// OpenMmapLog maps path, sized for capacity records, and finds the end of the
// valid records left by an earlier run.
func OpenMmapLog(path string, capacity int) (*MmapLog, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	defer f.Close() // the mapping stays valid after close
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := max(int64(capacity)*recordSize, st.Size())
	if err := f.Truncate(size); err != nil {
		return nil, err
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, int(size), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	l := &MmapLog{data: data}
	for (l.n+1)*recordSize <= len(data) {
		c, ok := decode(data[l.n*recordSize:])
		if !ok || c.Seq != uint64(l.n+1) {
			break
		}
		l.n++
	}
	return l, nil
}

// Append encodes straight into the mapped memory.
func (l *MmapLog) Append(c domain.Command) error {
	if (l.n+1)*recordSize > len(l.data) {
		return domain.ErrLogFull
	}
	encode(l.data[l.n*recordSize:], c)
	l.n++
	return nil
}

// From decodes records starting at seq.
func (l *MmapLog) From(seq uint64) (out []domain.Command) {
	for i := int(max(seq, 1) - 1); i < l.n; i++ {
		if c, ok := decode(l.data[i*recordSize:]); ok {
			out = append(out, c)
		}
	}
	return
}

// Close unmaps the file.
func (l *MmapLog) Close() error {
	if l.data == nil {
		return errors.New("already closed")
	}
	err := syscall.Munmap(l.data)
	l.data, l.n = nil, 0
	return err
}
