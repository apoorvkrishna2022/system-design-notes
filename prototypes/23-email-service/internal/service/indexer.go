package service

import (
	"sync"
	"sync/atomic"
	"time"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/repository"
)

// Indexing is asynchronous (Kafka -> Elasticsearch in the chapter): delivery does
// not wait for it, so a brand-new email can be briefly unsearchable.

type indexJob struct {
	user   string
	email  domain.Email
	remove bool
}

type Indexer struct {
	repository.SearchRepository
	jobs    chan indexJob
	pending sync.WaitGroup
	done    chan struct{}
	lag     atomic.Int64
}

func StartIndexer(repo repository.SearchRepository) *Indexer {
	x := &Indexer{SearchRepository: repo, jobs: make(chan indexJob, 1024), done: make(chan struct{})}
	go func() {
		defer close(x.done)
		for j := range x.jobs {
			time.Sleep(time.Duration(x.lag.Load()))
			// An index can always be rebuilt from metadata, so errors are not fatal.
			if j.remove {
				_ = x.Remove(j.user, j.email)
			} else {
				_ = x.Index(j.user, j.email)
			}
			x.pending.Done()
		}
	}()
	return x
}

func (x *Indexer) Enqueue(user string, e domain.Email, remove bool) {
	x.pending.Add(1)
	x.jobs <- indexJob{user, e, remove}
}

// SetLag delays indexing to make the asynchrony visible.
func (x *Indexer) SetLag(d time.Duration) { x.lag.Store(int64(d)) }

// WaitIdle blocks until queued documents are indexed.
func (x *Indexer) WaitIdle() { x.pending.Wait() }

func (x *Indexer) Close() {
	close(x.jobs)
	<-x.done
}
