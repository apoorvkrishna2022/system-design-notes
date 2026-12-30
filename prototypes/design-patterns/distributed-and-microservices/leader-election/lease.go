package main

import (
	"sync"
	"time"
)

type Lease struct {
	Holder  string
	Term    int // increases on every change of leader
	Expires time.Time
}

// LeaseRepository stands in for a strongly consistent store (etcd, ZooKeeper, a
// database row). The election is only as safe as its atomic compare-and-set.
type LeaseRepository struct {
	mu    sync.Mutex
	lease Lease
}

// TryAcquire renews for the current leader, or takes over an expired lease.
func (r *LeaseRepository) TryAcquire(id string, now time.Time, ttl time.Duration) (Lease, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case now.Before(r.lease.Expires) && r.lease.Holder != id:
		return r.lease, false
	case !now.Before(r.lease.Expires):
		r.lease.Term++
		r.lease.Holder = id
	}
	r.lease.Expires = now.Add(ttl)
	return r.lease, true
}

type Worker struct {
	ID    string
	Alive bool
	Runs  int // how often this worker ran the job
}

// Tick is one round of the election loop: everyone alive tries, one wins.
func Tick(workers []*Worker, repo *LeaseRepository, now time.Time, ttl time.Duration) (leader Lease) {
	for _, w := range workers {
		if !w.Alive {
			continue
		}
		if l, ok := repo.TryAcquire(w.ID, now, ttl); ok {
			w.Runs++
			leader = l
		}
	}
	return leader
}
