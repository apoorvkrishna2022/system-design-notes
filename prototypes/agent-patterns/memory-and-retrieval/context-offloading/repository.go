package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Offloader keeps bulky text out of the context window.
type Offloader interface {
	Put(content string) (name string, err error)
	Lines(name string, from, count int) (string, error)
	Grep(name, substring string) (string, error)
}

// dirStore is a folder of files. os.Root refuses any name that would leave it,
// including "..", absolute paths and symlinks pointing outside.
type dirStore struct {
	root *os.Root
	mu   sync.Mutex
	n    int
}

const maxReturn = 2000 // bytes any single read may put back into context

func (s *dirStore) Put(content string) (string, error) {
	s.mu.Lock()
	s.n++
	name := fmt.Sprintf("result-%d.txt", s.n)
	s.mu.Unlock()
	return name, s.root.WriteFile(name, []byte(content), 0o600)
}

func (s *dirStore) scan(name string, keep func(n int, line string) bool) (string, error) {
	f, err := s.root.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	var out strings.Builder
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		if keep(n, sc.Text()) {
			line := fmt.Sprintf("%d: %s\n", n, sc.Text())
			if out.Len()+len(line) > maxReturn {
				out.WriteString("[more lines not shown]\n")
				break
			}
			out.WriteString(line)
		}
	}
	return out.String(), sc.Err()
}

func (s *dirStore) Lines(name string, from, count int) (string, error) {
	if from < 1 || count < 1 || count > 100 {
		return "", errors.New("from must be >= 1 and count 1-100")
	}
	return s.scan(name, func(n int, _ string) bool { return n >= from && n < from+count })
}

func (s *dirStore) Grep(name, sub string) (string, error) {
	if sub == "" {
		return "", errors.New("substring must not be empty")
	}
	return s.scan(name, func(_ int, line string) bool { return strings.Contains(line, sub) })
}
