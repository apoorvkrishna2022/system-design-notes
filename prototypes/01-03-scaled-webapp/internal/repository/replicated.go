package repository

import (
	"fmt"
	"path/filepath"
	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/machine"
	"sync"
	"time"
)

// Cluster is one primary (takes writes) plus read replicas. Replication is
// asynchronous log shipping: each replica repeatedly pulls the records it has
// not seen and applies them. The pull interval plus delay is the "lag".
type Cluster struct {
	mu       sync.RWMutex
	primary  *DB
	replicas []*DB
	next     int
	lag      time.Duration
	stop     map[*DB]chan struct{}
	wg       sync.WaitGroup
}

// NewCluster builds a primary and n replicas, each on its own 4-core machine.
func NewCluster(dir, name string, n int, lag time.Duration) (*Cluster, error) {
	c := &Cluster{lag: lag, stop: map[*DB]chan struct{}{}}
	for i := 0; i <= n; i++ {
		node := fmt.Sprintf("%s-db%d", name, i)
		db, err := NewDB(node, machine.New(4), filepath.Join(dir, node+".wal"))
		if err != nil {
			return nil, err
		}
		if i == 0 {
			c.primary = db
		} else {
			c.replicas = append(c.replicas, db)
			c.follow(db, c.primary, 0)
		}
	}
	return c, nil
}

// follow starts copying src's log, from position pos, into dst.
func (c *Cluster) follow(dst, src *DB, pos int) {
	stop := make(chan struct{})
	c.stop[dst] = stop
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case <-stop:
				return
			case <-time.After(c.lag):
			}
			batch := src.logFrom(pos)
			pos += len(batch)
			dst.mu.Lock()
			for _, p := range batch {
				if p.LSN > dst.lsn && dst.applyLocked(p) != nil {
					break
				}
			}
			dst.mu.Unlock()
		}
	}()
}

func (c *Cluster) Primary() *DB {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.primary
}

func (c *Cluster) Write(p domain.Post) (int, error) { return c.Primary().Write(p) }

// Read spreads reads over replicas. minLSN implements read-your-own-writes: a
// replica that has not reached the caller's last write is skipped, and the
// primary answers if none qualifies.
func (c *Cluster) Read(user string, limit, minLSN int) []domain.Post {
	c.mu.Lock()
	db := c.primary
	for i := 0; i < len(c.replicas); i++ {
		r := c.replicas[c.next%len(c.replicas)]
		c.next++
		if r.Alive() && r.LSN() >= minLSN {
			db = r
			break
		}
	}
	c.mu.Unlock()
	return db.Read(user, limit, 0)
}

// Failover promotes the most caught-up replica. It returns how many writes the
// old primary had acknowledged that the new one never received: the price of
// asynchronous replication.
func (c *Cluster) Failover() (newPrimary string, lost int, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	best := -1
	for i, r := range c.replicas {
		if r.Alive() && (best < 0 || r.LSN() > c.replicas[best].LSN()) {
			best = i
		}
	}
	if best < 0 {
		return "", 0, fmt.Errorf("no replica to promote")
	}
	old := c.primary
	old.Kill()
	for db, ch := range c.stop { // stop every follower before rewiring
		close(ch)
		delete(c.stop, db)
	}
	c.wg.Wait()
	c.primary = c.replicas[best]
	c.replicas = append(c.replicas[:best:best], c.replicas[best+1:]...)
	lost = old.LSN() - c.primary.LSN()
	for _, r := range c.replicas {
		// Send the new primary's whole log; applying is idempotent.
		c.follow(r, c.primary, 0)
	}
	return c.primary.Name, lost, nil
}

// Recover is the chapter's "data recovery script": read the dead primary's WAL
// from its disk and re-apply the records the new primary is missing.
func (c *Cluster) Recover(walPath string) (int, error) {
	recs, err := ReadWAL(walPath)
	if err != nil {
		return 0, err
	}
	db := c.Primary()
	db.mu.Lock()
	defer db.mu.Unlock()
	n := 0
	for _, p := range recs {
		if !db.seen[p.ID] {
			p.LSN = db.lsn + 1
			if err := db.applyLocked(p); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

func (c *Cluster) Close() {
	c.mu.Lock()
	for db, ch := range c.stop {
		close(ch)
		delete(c.stop, db)
	}
	all := append([]*DB{c.primary}, c.replicas...)
	c.mu.Unlock()
	c.wg.Wait()
	for _, db := range all {
		db.Close()
	}
}

// Seed loads the primary and waits for every replica to copy the rows.
func (c *Cluster) Seed(posts []domain.Post) {
	c.Primary().Seed(posts)
	for _, r := range c.replicas {
		for r.LSN() < c.Primary().LSN() {
			time.Sleep(time.Millisecond)
		}
	}
}

// ReadCount is the number of reads served by all nodes together.
func (c *Cluster) ReadCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	n := c.primary.ReadCount()
	for _, r := range c.replicas {
		n += r.ReadCount()
	}
	return n
}
