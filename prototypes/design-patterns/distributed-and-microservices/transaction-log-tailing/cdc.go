package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"strings"
)

type Change struct {
	ID, Name string // empty Name = delete
}

// ProductRepository appends every change to a log file before applying it,
// like a database write-ahead log.
type ProductRepository struct {
	log  *os.File
	rows map[string]string
}

func OpenProductRepository(path string) (*ProductRepository, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	return &ProductRepository{log: f, rows: map[string]string{}}, err
}

func (r *ProductRepository) Save(c Change) error {
	if err := json.NewEncoder(r.log).Encode(c); err != nil {
		return err
	}
	if c.Name == "" {
		delete(r.rows, c.ID)
	} else {
		r.rows[c.ID] = c.Name
	}
	return nil
}

func (r *ProductRepository) Close() error { return r.log.Close() }

// SearchIndex is a downstream copy maintained only from the log.
type SearchIndex struct {
	Docs   map[string]string
	Offset int64 // checkpoint; persist it together with the index
}

func NewSearchIndex() *SearchIndex { return &SearchIndex{Docs: map[string]string{}} }

// Tail applies complete log records past the checkpoint. The application never
// writes to the index itself, so it cannot forget to.
func (s *SearchIndex) Tail(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if _, err := f.Seek(s.Offset, io.SeekStart); err != nil {
		return 0, err
	}
	in := bufio.NewReader(f)
	n := 0
	for {
		line, err := in.ReadString('\n')
		if !strings.HasSuffix(line, "\n") {
			// EOF or a half-written record: retry from the same offset later.
			if err == io.EOF {
				err = nil
			}
			return n, err
		}
		var c Change
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return n, err
		}
		if c.Name == "" {
			delete(s.Docs, c.ID)
		} else {
			s.Docs[c.ID] = c.Name
		}
		s.Offset += int64(len(line))
		n++
	}
}
