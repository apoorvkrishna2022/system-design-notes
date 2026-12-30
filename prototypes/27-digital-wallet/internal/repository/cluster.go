package repository

import (
	"time"

	"prototypes/27-digital-wallet/internal/fnv"
)

// Cluster routes accounts to shards and charges a network delay per remote call.
type Cluster struct {
	Shards []AccountShard
	RTT    time.Duration
}

// NewCluster creates n empty shards.
func NewCluster(n int, rtt time.Duration) *Cluster {
	c := &Cluster{RTT: rtt}
	for range n {
		c.Shards = append(c.Shards, NewShard())
	}
	return c
}

// ShardOf returns the shard index of an account (hash mod N).
func (c *Cluster) ShardOf(account string) int { return int(fnv.Sum64(account) % uint64(len(c.Shards))) }

// Shard returns the shard holding account, without a network delay.
func (c *Cluster) Shard(account string) AccountShard { return c.Shards[c.ShardOf(account)] }

// Call stands for one network round trip to the shard holding account.
func (c *Cluster) Call(account string) AccountShard {
	time.Sleep(c.RTT)
	return c.Shard(account)
}

// Open creates an account.
func (c *Cluster) Open(account string, cents int64) { c.Shard(account).Open(account, cents) }

// Balance reads one account.
func (c *Cluster) Balance(account string) (int64, bool) { return c.Shard(account).Balance(account) }

// Total sums every balance. Transfers must never change it.
func (c *Cluster) Total() (t int64) {
	for _, s := range c.Shards {
		t += s.Total()
	}
	return
}
