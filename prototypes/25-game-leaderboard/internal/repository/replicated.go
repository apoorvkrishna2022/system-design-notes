package repository

import "sync"

type write struct {
	user       string
	score, seq int64
}

// Replicated is a primary with an asynchronous replica. Reads and writes go to
// the primary; the replica lags by whatever Replicate has not yet shipped, and
// those writes are lost on failover.
type Replicated struct {
	mu sync.Mutex
	*SortedSet
	replica *SortedSet
	backlog []write
}

func NewReplicated() *Replicated {
	return &Replicated{SortedSet: NewSortedSet(), replica: NewSortedSet()}
}

func (r *Replicated) IncrBy(user string, points, seq int64) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	score := r.SortedSet.IncrBy(user, points, seq)
	r.backlog = append(r.backlog, write{user, score, seq})
	return score
}

func (r *Replicated) Set(user string, score, seq int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.SortedSet.Set(user, score, seq)
	r.backlog = append(r.backlog, write{user, score, seq})
}

// Replicate ships the pending writes to the replica.
func (r *Replicated) Replicate() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, w := range r.backlog {
		r.replica.Set(w.user, w.score, w.seq)
	}
	r.backlog = nil
}

// Failover promotes the replica after the primary dies and returns how many
// writes never reached it. Do not call it while other goroutines read.
func (r *Replicated) Failover() (lost int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lost = len(r.backlog)
	r.SortedSet, r.replica, r.backlog = r.replica, NewSortedSet(), nil
	return lost
}
