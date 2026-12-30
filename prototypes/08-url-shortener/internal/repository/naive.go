package repository

// The BAD implementation of URLIndex, kept to show why the unique constraint
// matters: it checks and then writes in two separate steps.

import (
	"sync"
	"time"

	"prototypes/08-url-shortener/internal/domain"
)

type CheckThenActIndex struct {
	mu     sync.Mutex
	codes  map[string]string
	Writes int // how many callers believed they were first
}

func NewCheckThenActIndex() *CheckThenActIndex {
	return &CheckThenActIndex{codes: map[string]string{}}
}

func (i *CheckThenActIndex) Lookup(longURL string) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if c, ok := i.codes[longURL]; ok {
		return c, nil
	}
	return "", domain.ErrNotFound
}

func (i *CheckThenActIndex) Claim(longURL, code string) (string, error) {
	old, err := i.Lookup(longURL) // check ...
	if err == nil {
		return old, nil
	}
	time.Sleep(time.Millisecond) // ... a network round trip passes ...
	i.mu.Lock()                  // ... then act, without checking again
	defer i.mu.Unlock()
	i.codes[longURL] = code
	i.Writes++
	return code, nil
}
