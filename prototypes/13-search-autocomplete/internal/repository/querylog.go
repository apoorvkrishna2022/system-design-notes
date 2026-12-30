package repository

// A log file with one line per search: unix time, weight, query. Appending is
// the cheapest write there is, and nothing is indexed: readers scan it all.

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"prototypes/13-search-autocomplete/internal/domain"
)

// FileLog implements QueryLog.
type FileLog struct {
	mu   sync.Mutex
	path string
	f    *os.File
	w    *bufio.Writer // batches small writes into large ones
}

func OpenFileLog(path string) (*FileLog, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	return &FileLog{path: path, f: f, w: bufio.NewWriter(f)}, nil
}

func (l *FileLog) Append(e domain.LogEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, err := fmt.Fprintf(l.w, "%d\t%d\t%s\n", e.At.Unix(), e.Weight, e.Query)
	return err
}

func (l *FileLog) Scan(visit func(domain.LogEntry)) error {
	l.mu.Lock()
	err := l.w.Flush()
	var size int64
	if err == nil {
		// Read only what is complete now: searches keep arriving during the
		// scan, and a half-written line would count as a shorter query.
		var info os.FileInfo
		if info, err = l.f.Stat(); err == nil {
			size = info.Size()
		}
	}
	l.mu.Unlock()
	if err != nil {
		return err
	}
	f, err := os.Open(l.path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(io.LimitReader(f, size))
	for sc.Scan() {
		parts := strings.SplitN(sc.Text(), "\t", 3)
		if len(parts) != 3 {
			continue // a torn last line after a crash
		}
		at, err1 := strconv.ParseInt(parts[0], 10, 64)
		weight, err2 := strconv.Atoi(parts[1])
		if err1 == nil && err2 == nil {
			visit(domain.LogEntry{At: time.Unix(at, 0), Weight: weight, Query: parts[2]})
		}
	}
	return sc.Err()
}

// Size is the number of bytes written so far.
func (l *FileLog) Size() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.w.Flush()
	info, err := l.f.Stat()
	if err != nil {
		return 0
	}
	return info.Size()
}

func (l *FileLog) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.w.Flush(); err != nil {
		return err
	}
	return l.f.Close()
}
