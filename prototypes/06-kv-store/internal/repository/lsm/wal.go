package lsm

import (
	"bufio"
	"errors"
	"io"
	"os"
)

// The commit log (write-ahead log) is the durability half of the write path:
// append the record to a file BEFORE putting it in memory. Appending is
// sequential I/O, so it is cheap. After a crash the memtable is gone, and
// replaying this log rebuilds it.
type wal struct {
	f    *os.File
	sync bool // fsync every write (safest, slowest)
}

// openWAL replays the existing log into apply, cuts off a torn tail left by a
// crash in the middle of a write, and leaves the file ready for appending.
func openWAL(path string, sync bool, apply func(record)) (*wal, int, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, 0, err
	}
	br := bufio.NewReader(f)
	var good int64
	replayed := 0
	for {
		r, n, err := readRecord(br)
		if errors.Is(err, io.EOF) || errors.Is(err, errCorrupt) {
			break
		}
		if err != nil {
			f.Close()
			return nil, 0, err
		}
		apply(r)
		good += int64(n)
		replayed++
	}
	if err := f.Truncate(good); err != nil {
		f.Close()
		return nil, 0, err
	}
	if _, err := f.Seek(good, io.SeekStart); err != nil {
		f.Close()
		return nil, 0, err
	}
	return &wal{f: f, sync: sync}, replayed, nil
}

func (w *wal) append(r record) error {
	if _, err := w.f.Write(appendRecord(nil, r)); err != nil {
		return err
	}
	if w.sync {
		return w.f.Sync()
	}
	// Without fsync the data is in the OS page cache: it survives a process
	// crash but not a power cut. Syncing periodically instead of per write is
	// a common production trade-off.
	return nil
}

// reset empties the log once its contents are safely in an SSTable.
func (w *wal) reset() error {
	if err := w.f.Truncate(0); err != nil {
		return err
	}
	_, err := w.f.Seek(0, io.SeekStart)
	return err
}
