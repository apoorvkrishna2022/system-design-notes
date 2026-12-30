package repository

import (
	"os"
	"strconv"
	"strings"
	"sync"
)

// FileCounter is the durable, central source of blocks.
type FileCounter struct {
	mu    sync.Mutex
	path  string
	next  uint64
	Calls int
}

func OpenFileCounter(path string, start uint64) (*FileCounter, error) {
	c := &FileCounter{path: path, next: start}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	c.next, err = strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
	return c, err
}

// Lease reserves [from, from+size). The new high-water mark is made durable
// BEFORE the block is handed out, so a restart can never re-issue it.
func (c *FileCounter) Lease(size uint64) (uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	from := c.next
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strconv.FormatUint(from+size, 10)), 0o600); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp, c.path); err != nil { // atomic replace
		return 0, err
	}
	c.next = from + size
	c.Calls++
	return from, nil
}
