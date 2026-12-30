package main

import (
	"slices"
	"sync"
)

// Episode is one thing that happened, with what was learned from it.
type Episode struct {
	Seq        int // order of recording
	Task       string
	Actions    []string
	Succeeded  bool
	Lesson     string
	Importance int // 1-10
}

// EpisodeRepository is an append-only log of experience. In production: a
// vector database with timestamps.
type EpisodeRepository interface {
	Add(e Episode)
	All() []Episode
}

type memoryEpisodes struct {
	mu   sync.Mutex
	list []Episode
}

func (r *memoryEpisodes) Add(e Episode) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e.Seq = len(r.list) + 1
	r.list = append(r.list, e)
}

func (r *memoryEpisodes) All() []Episode {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.list)
}
