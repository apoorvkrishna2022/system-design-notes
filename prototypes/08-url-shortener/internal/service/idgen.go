package service

// Unique IDs for base62 (chapter 7 covers the general problem).
//
// We use range allocation: a tiny central counter (stands for ZooKeeper, etcd
// or a database sequence) leases blocks of IDs to web servers, which then
// issue them from memory. One coordination call per block, and no two servers
// can ever produce the same ID. A crashed server wastes the rest of its block;
// gaps are harmless because there are 3.5 trillion codes.
//
// Why not Snowflake IDs? They use ~63 bits, which is 10-11 base62 characters.
// A shortener wants short codes, so dense counters win here.

import (
	"sync"

	"prototypes/08-url-shortener/internal/repository"
)

// IDGen is the per-web-server view: it spends its block, then leases another.
type IDGen struct {
	mu        sync.Mutex
	counter   repository.CounterRepository
	size      uint64
	next, end uint64
}

func NewIDGen(c repository.CounterRepository, blockSize uint64) *IDGen {
	return &IDGen{counter: c, size: blockSize}
}

func (g *IDGen) Next() (uint64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.next == g.end {
		from, err := g.counter.Lease(g.size)
		if err != nil {
			return 0, err
		}
		g.next, g.end = from, from+g.size
	}
	id := g.next
	g.next++
	return id, nil
}
