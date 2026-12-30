// Package discovery is service discovery (ZooKeeper in the chapter). A chat
// server registers an entry that only lives while it keeps renewing it, like a
// ZooKeeper "ephemeral node": if the server dies, nobody has to clean up.
package discovery

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
)

// Server describes a chat server.
type Server struct {
	ID, Addr, Region string
	Capacity, Load   int
}

type lease struct {
	Server
	expires time.Time
}

// Registry knows which chat servers are alive.
type Registry struct {
	mu     sync.Mutex
	ttl    time.Duration
	now    func() time.Time
	leases map[string]lease
}

// New creates a registry whose leases last ttl.
func New(ttl time.Duration, now func() time.Time) *Registry {
	return &Registry{ttl: ttl, now: now, leases: map[string]lease{}}
}

// Renew registers a server or extends its lease, reporting its current load.
func (r *Registry) Renew(s Server) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.leases[s.ID] = lease{s, r.now().Add(r.ttl)}
}

// Alive lists servers with a current lease, sorted by id.
func (r *Registry) Alive() []Server {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Server
	for id, l := range r.leases {
		if r.now().After(l.expires) {
			delete(r.leases, id)
			continue
		}
		out = append(out, l.Server)
	}
	slices.SortFunc(out, func(a, b Server) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// Pick recommends a server: same region first, then the lowest load relative
// to capacity. It also counts the new client at once, so that a burst of
// clients between two heartbeats does not all land on the same server.
func (r *Registry) Pick(region string) (Server, error) {
	var best *Server
	score := func(s Server) float64 {
		v := float64(s.Load) / float64(s.Capacity)
		if s.Region != region {
			v += 10
		}
		return v
	}
	for _, s := range r.Alive() {
		if s.Load < s.Capacity && (best == nil || score(s) < score(*best)) {
			best = &s
		}
	}
	if best == nil {
		return Server{}, errors.New("no chat server available")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if l, ok := r.leases[best.ID]; ok {
		l.Load++
		r.leases[best.ID] = l
	}
	return *best, nil
}
