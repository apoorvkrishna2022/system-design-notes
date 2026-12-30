package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"sync"
)

// Fact is one thing known about a user. Old versions are kept, marked, so a
// wrong update can be audited and undone.
type Fact struct {
	User, Key, Value string
	Version          int
	Superseded       bool
}

// FactRepository is the long-term store. In production: a database table keyed
// by (user, key), often with a vector column for recall.
type FactRepository interface {
	Upsert(user, key, value string) (Fact, error)
	Current(user string) []Fact // newest version of each key, sorted by key
	History(user, key string) []Fact
}

// fileFacts keeps facts in memory and rewrites a JSON file on every change.
type fileFacts struct {
	mu    sync.Mutex
	path  string
	facts []Fact
}

func openFacts(path string) (*fileFacts, error) {
	r := &fileFacts{path: path}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return nil, err
	}
	return r, json.Unmarshal(b, &r.facts)
}

func (r *fileFacts) Upsert(user, key, value string) (Fact, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	next := slices.Clone(r.facts)
	version := 1
	for i, f := range next {
		if f.User == user && f.Key == key && !f.Superseded {
			if f.Value == value {
				return f, nil // nothing new
			}
			next[i].Superseded, version = true, f.Version+1
		}
	}
	f := Fact{User: user, Key: key, Value: value, Version: version}
	next = append(next, f)
	b, err := json.Marshal(next)
	if err != nil {
		return f, err
	}
	// Write then rename, so a crash never leaves half a file.
	if err := os.WriteFile(r.path+".tmp", b, 0o600); err != nil {
		return f, err
	}
	if err := os.Rename(r.path+".tmp", r.path); err != nil {
		return f, err
	}
	r.facts = next
	return f, nil
}

func (r *fileFacts) filter(keep func(Fact) bool) []Fact {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Fact
	for _, f := range r.facts {
		if keep(f) {
			out = append(out, f)
		}
	}
	return out
}

func (r *fileFacts) Current(user string) []Fact {
	out := r.filter(func(f Fact) bool { return f.User == user && !f.Superseded })
	slices.SortFunc(out, func(a, b Fact) int { return cmpString(a.Key, b.Key) })
	return out
}

func (r *fileFacts) History(user, key string) []Fact {
	return r.filter(func(f Fact) bool { return f.User == user && f.Key == key })
}
