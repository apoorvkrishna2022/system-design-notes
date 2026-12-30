package repository

import (
	"fmt"
	"path/filepath"
	"sync"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/lsm"
)

// Each partition has a leader and a follower replica. The chapter picks
// consistency over availability: a write is acknowledged only when BOTH have it,
// so during a failure that user's updates are briefly refused rather than
// silently lost.

type replica struct {
	db   *lsm.DB
	down bool
}

type Partition struct {
	mu               sync.RWMutex
	dir              string
	leader, follower *replica
	gen              int
}

func openPartition(dir string) (*Partition, error) {
	p := &Partition{dir: dir}
	var err error
	if p.leader, err = p.newReplica(); err != nil {
		return nil, err
	}
	p.follower, err = p.newReplica()
	return p, err
}

func (p *Partition) newReplica() (*replica, error) {
	p.gen++
	db, err := lsm.Open(filepath.Join(p.dir, fmt.Sprintf("replica%d", p.gen)), 256)
	return &replica{db: db}, err
}

func (p *Partition) write(batch ...lsm.KV) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.leader.down || p.follower.down {
		return domain.ErrUnavailable
	}
	// Synchronous replication. A real system must also repair the case where one
	// replica takes the write and the other fails halfway (consensus logs).
	if err := p.follower.db.Write(batch...); err != nil {
		return err
	}
	return p.leader.db.Write(batch...)
}

func (p *Partition) get(key string) ([]byte, bool, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.leader.down {
		return nil, false, domain.ErrUnavailable
	}
	v, ok := p.leader.db.Get(key)
	return v, ok, nil
}

func (p *Partition) scan(prefix string) ([]lsm.KV, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.leader.down {
		return nil, domain.ErrUnavailable
	}
	return p.leader.db.Scan(prefix), nil
}

// KillLeader simulates the leader machine dying.
func (p *Partition) KillLeader() {
	p.mu.Lock()
	p.leader.down = true
	p.mu.Unlock()
}

// Failover promotes the follower (it has every acknowledged write) and builds a
// fresh follower by copying the data. In production a coordinator decides this
// by consensus, so two nodes never both believe they are leader.
func (p *Partition) Failover() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	fresh, err := p.newReplica()
	if err != nil {
		return err
	}
	if err := fresh.db.Write(p.follower.db.Scan("")...); err != nil {
		return err
	}
	p.leader.db.Close()
	p.leader, p.follower = p.follower, fresh
	return nil
}

func (p *Partition) close() {
	p.leader.db.Close()
	p.follower.db.Close()
}
