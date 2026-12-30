package service

import (
	"errors"
	"sync"
	"time"

	"prototypes/07-unique-id/internal/clock"
	"prototypes/07-unique-id/internal/domain"
	"prototypes/07-unique-id/internal/repository"
)

// Snowflake's uniqueness rests on one assumption: no two LIVE generators share
// a (dc, machine) pair. Someone has to hand the numbers out. Registry does what
// ZooKeeper or etcd would: it leases worker IDs that expire unless renewed, so
// a dead server's ID is eventually recycled.
type Registry struct {
	mu     sync.Mutex // makes check-then-lease one step
	leases repository.LeaseRepository
	clock  clock.Clock
	ttl    time.Duration
}

// NewRegistry hands out leases valid for ttl.
func NewRegistry(leases repository.LeaseRepository, c clock.Clock, ttl time.Duration) *Registry {
	return &Registry{leases: leases, clock: c, ttl: ttl}
}

// Acquire gives owner the lowest free worker ID, split into dc and machine.
func (r *Registry) Acquire(owner string) (dc, machine int, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.clock.NowMillis()
	for id := 0; id < 1<<(domain.DCBits+domain.MachineBits); id++ {
		if l, ok := r.leases.Get(id); !ok || l.Expires <= now || l.Owner == owner {
			r.leases.Put(id, domain.Lease{Owner: owner, Expires: now + r.ttl.Milliseconds()})
			return id >> domain.MachineBits, id & domain.MaxMachine, nil
		}
	}
	return 0, 0, errors.New("all 1024 worker ids are leased")
}

// Renew is the heartbeat. A false result means the lease is lost and the
// generator MUST stop minting, because someone else may hold the ID now.
func (r *Registry) Renew(owner string, dc, machine int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.clock.NowMillis()
	id := dc<<domain.MachineBits | machine
	l, ok := r.leases.Get(id)
	if !ok || l.Owner != owner || l.Expires <= now {
		return false
	}
	l.Expires = now + r.ttl.Milliseconds()
	r.leases.Put(id, l)
	return true
}
