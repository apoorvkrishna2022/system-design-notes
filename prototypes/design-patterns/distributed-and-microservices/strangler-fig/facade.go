package main

import "sync"

type Handler func(userID int, path string) string

type Route struct {
	Legacy, Modern Handler
	Percent        int  // share of users sent to Modern
	Shadow         bool // also call Modern and compare, but answer from Legacy
}

// Facade sits in front of both systems. Migration = changing its table, one
// route at a time; rollback = changing it back.
type Facade struct {
	mu         sync.Mutex
	routes     map[string]*Route
	Mismatches []string
}

func NewFacade() *Facade { return &Facade{routes: map[string]*Route{}} }

func (f *Facade) Set(path string, r Route) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routes[path] = &r
}

func (f *Facade) Handle(userID int, path string) string {
	f.mu.Lock()
	p := f.routes[path]
	f.mu.Unlock()
	if p == nil {
		return "404"
	}
	// Bucketing by user keeps each user on one side between requests.
	if p.Modern != nil && userID%100 < p.Percent {
		return p.Modern(userID, path)
	}
	out := p.Legacy(userID, path)
	// Shadowing is only safe for reads: a write would happen twice.
	if p.Shadow && p.Modern != nil {
		if got := p.Modern(userID, path); got != out {
			f.mu.Lock()
			f.Mismatches = append(f.Mismatches, got+" != "+out)
			f.mu.Unlock()
		}
	}
	return out
}
