package service

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"
	"time"

	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/repository"
)

// Cluster simulates several brokers in one process. Each broker has its own
// directory on disk. Calls between brokers are method calls standing in for the
// network. The fields below "topics" play the role of the metadata store and
// controller (ZooKeeper or KRaft in real Kafka): who is alive, who leads each
// partition, and which replicas are in sync.
type Cluster struct {
	mu      sync.Mutex
	open    repository.LogFactory
	cfg     Config
	brokers []*broker
	topics  map[string][]*partition
	events  []string // human readable history, printed by the demo

	dropAcks int // fault injection: lose the next N producer responses
}

// Config holds the durability/availability knobs from the chapter.
type Config struct {
	Brokers      int
	MaxLag       uint64        // replica.lag.max.messages
	MinISR       int           // min.insync.replicas, checked for acks=all
	UncleanElect bool          // allow an out-of-sync replica to become leader
	AckTimeout   time.Duration // how long acks=all waits
}

type broker struct {
	id      int
	alive   bool
	stalled bool // follower fetches paused: slow disk, GC pause, bad network
}

type partition struct {
	topic    string
	id       int
	leader   int // -1 = offline
	epoch    uint32
	isr      []int
	replicas []int // replica distribution plan
	copies   map[int]*replica
}

// NewCluster builds a cluster whose replicas are stored by open.
func NewCluster(open repository.LogFactory, cfg Config) *Cluster {
	if cfg.MaxLag == 0 {
		cfg.MaxLag = 4
	}
	if cfg.AckTimeout == 0 {
		cfg.AckTimeout = 200 * time.Millisecond
	}
	c := &Cluster{open: open, cfg: cfg, topics: map[string][]*partition{}}
	for i := range cfg.Brokers {
		c.brokers = append(c.brokers, &broker{id: i, alive: true})
	}
	return c
}

func (c *Cluster) logf(format string, args ...any) {
	c.events = append(c.events, fmt.Sprintf(format, args...))
}

// DrainEvents returns and clears the controller's history.
func (c *Cluster) DrainEvents() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	ev := c.events
	c.events = nil
	return ev
}

// CreateTopic places each partition's replicas on DIFFERENT brokers, rotating
// the starting broker so leadership is spread evenly.
func (c *Cluster) CreateTopic(name string, partitions, replication int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if replication > len(c.brokers) || replication < 1 || partitions < 1 {
		return fmt.Errorf("need 1 <= replication <= %d brokers and partitions >= 1", len(c.brokers))
	}
	if c.topics[name] != nil {
		return fmt.Errorf("topic %q exists", name)
	}
	var ps []*partition
	for i := range partitions {
		p := &partition{topic: name, id: i, copies: map[int]*replica{}}
		for r := range replication {
			b := (i + r) % len(c.brokers)
			lg, err := c.open(b, name, i)
			if err != nil {
				return err
			}
			rep, err := newReplica(lg)
			if err != nil {
				return err
			}
			p.copies[b] = rep
			p.replicas = append(p.replicas, b)
		}
		p.leader, p.isr = p.replicas[0], slices.Clone(p.replicas)
		ps = append(ps, p)
	}
	c.topics[name] = ps
	return nil
}

func (c *Cluster) partition(topic string, id int) (*partition, error) {
	ps := c.topics[topic]
	if id < 0 || id >= len(ps) {
		return nil, fmt.Errorf("%w: %s-%d", domain.ErrUnknownTopic, topic, id)
	}
	return ps[id], nil
}

// Partitions returns the partition count of a topic.
func (c *Cluster) Partitions(topic string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.topics[topic])
}

// Leader is what a producer asks for and caches (the routing table).
func (c *Cluster) Leader(topic string, id int) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.partition(topic, id)
	if err != nil {
		return -1, err
	}
	if p.leader < 0 {
		return -1, domain.ErrOffline
	}
	return p.leader, nil
}

// Produce is the request handler on broker `to` for one batch.
// It returns the offset of the last record of the batch.
func (c *Cluster) Produce(to int, topic string, id int, recs []domain.Record, acks domain.Acks) (uint64, error) {
	c.mu.Lock()
	p, last, err := c.appendLocked(to, topic, id, recs, acks)
	lost := err == nil && acks != domain.AcksNone && c.dropAcks > 0
	if lost {
		c.dropAcks--
	}
	var epoch uint32
	if err == nil {
		epoch = p.epoch
	}
	c.mu.Unlock()
	if err != nil {
		return 0, err
	}
	if acks == domain.AcksAll {
		if err := c.awaitHW(p, last, epoch); err != nil {
			return 0, err
		}
	}
	if lost {
		return 0, domain.ErrNoResponse // written, but the producer never hears about it
	}
	return last, nil
}

func (c *Cluster) appendLocked(to int, topic string, id int, recs []domain.Record, acks domain.Acks) (*partition, uint64, error) {
	p, err := c.partition(topic, id)
	if err != nil {
		return nil, 0, err
	}
	switch {
	case p.leader < 0:
		return nil, 0, domain.ErrOffline
	case to != p.leader || !c.brokers[to].alive:
		return nil, 0, domain.ErrNotLeader
	case acks == domain.AcksAll && len(p.isr) < c.cfg.MinISR:
		return nil, 0, fmt.Errorf("%w: isr=%v, need %d", domain.ErrNotEnough, p.isr, c.cfg.MinISR)
	case len(recs) == 0:
		return nil, 0, errors.New("empty batch")
	}
	lead := p.copies[to]

	// Idempotent producer: the leader remembers the last sequence number per
	// producer. A retried batch is recognised and NOT appended again.
	if pid := recs[0].ProducerID; pid != 0 {
		st, seen := lead.producers[pid]
		lastSeq := recs[len(recs)-1].Seq
		if seen && lastSeq <= st.seq {
			return p, st.offset - uint64(st.seq-lastSeq), nil
		}
		if (seen && recs[0].Seq != st.seq+1) || (!seen && recs[0].Seq != 0) {
			return nil, 0, domain.ErrSequence
		}
	}

	now, off := time.Now().UnixMilli(), lead.log.EndOffset()
	batch := slices.Clone(recs)
	for i := range batch {
		batch[i].Offset, batch[i].Epoch = off+uint64(i), p.epoch
		if batch[i].Timestamp == 0 {
			batch[i].Timestamp = now
		}
	}
	if err := lead.append(batch); err != nil {
		return nil, 0, err
	}
	c.advanceHW(p) // the ISR is judged after followers fetch, not before
	return p, batch[len(batch)-1].Offset, nil
}

// awaitHW blocks until the record is committed. In real Kafka the followers'
// own fetch loops move the watermark; here each loop iteration lets them pull
// once, so the demo does not depend on goroutine timing.
func (c *Cluster) awaitHW(p *partition, offset uint64, epoch uint32) error {
	deadline := time.Now().Add(c.cfg.AckTimeout)
	for {
		c.mu.Lock()
		if p.leader >= 0 {
			c.fetchFollowers(p)
		}
		done := p.leader >= 0 && p.copies[p.leader].hw > offset
		tooFew := len(p.isr) < c.cfg.MinISR
		moved := p.epoch != epoch
		c.mu.Unlock()
		if moved {
			// A new leader may not have the record, and may have stored
			// another one at this offset. Let the producer retry.
			return fmt.Errorf("%w: leader changed after append", domain.ErrNotLeader)
		}
		if done && tooFew {
			// The ISR shrank while we waited: "committed" would mean fewer
			// copies than promised, so do not claim success.
			return fmt.Errorf("%w after append", domain.ErrNotEnough)
		}
		if done {
			return nil
		}
		if time.Now().After(deadline) {
			return domain.ErrAckTimeout
		}
		time.Sleep(time.Millisecond)
	}
}

// Tick makes every follower pull once. Serve mode calls it on a timer.
func (c *Cluster) Tick() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, ps := range c.topics {
		for _, p := range ps {
			if p.leader >= 0 {
				c.fetchFollowers(p)
			}
		}
	}
}

// fetchFollowers is the replication protocol: followers PULL from the leader.
func (c *Cluster) fetchFollowers(p *partition) {
	lead := p.copies[p.leader]
	for _, b := range p.replicas {
		if b == p.leader || !c.brokers[b].alive || c.brokers[b].stalled {
			continue
		}
		f := p.copies[b]
		if n, err := f.reconcile(lead); err != nil {
			c.logf("broker %d reconcile failed: %v", b, err)
			continue
		} else if n > 0 {
			c.logf("broker %d truncated %d divergent records from %s-%d", b, n, p.topic, p.id)
		}
		recs, err := lead.log.Read(f.log.EndOffset(), 500)
		if err == nil {
			err = f.append(recs)
		}
		if err != nil {
			c.logf("broker %d fetch failed: %v", b, err)
			continue
		}
		f.hw = min(lead.hw, f.log.EndOffset())
		if !slices.Contains(p.isr, b) && f.log.EndOffset() == lead.log.EndOffset() {
			p.isr = append(p.isr, b)
			c.logf("%s-%d: broker %d caught up, ISR grows to %v", p.topic, p.id, b, p.isr)
		}
	}
	c.shrinkISR(p)
	c.advanceHW(p)
}

// shrinkISR drops followers that fell too far behind, so one slow broker cannot
// stall acks=all forever. The price: fewer copies of new data.
func (c *Cluster) shrinkISR(p *partition) {
	leo := p.copies[p.leader].log.EndOffset()
	for _, b := range slices.Clone(p.isr) {
		if b != p.leader && leo-p.copies[b].log.EndOffset() > c.cfg.MaxLag {
			p.isr = remove(p.isr, b)
			c.logf("%s-%d: broker %d lags > %d messages, ISR shrinks to %v", p.topic, p.id, b, c.cfg.MaxLag, p.isr)
		}
	}
}

// advanceHW: committed = the shortest log among the in-sync replicas.
func (c *Cluster) advanceHW(p *partition) {
	lead := p.copies[p.leader]
	hw := lead.log.EndOffset()
	for _, b := range p.isr {
		hw = min(hw, p.copies[b].log.EndOffset())
	}
	lead.hw = max(lead.hw, hw)
}

// Kill crashes a broker. The controller removes it from every ISR and elects
// new leaders for the partitions it was leading.
func (c *Cluster) Kill(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if id < 0 || id >= len(c.brokers) {
		return fmt.Errorf("no broker %d", id)
	}
	c.brokers[id].alive = false
	c.eachPartition(func(p *partition) {
		// The last ISR member stays listed: it is the only replica known to
		// hold all committed data, so we wait for it to come back.
		if len(p.isr) > 1 {
			p.isr = remove(p.isr, id)
		}
		if p.leader == id {
			c.elect(p)
		}
	})
	return nil
}

// Restart brings a broker back. It rejoins as a follower and must catch up
// before it re-enters the ISR.
func (c *Cluster) Restart(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if id < 0 || id >= len(c.brokers) {
		return fmt.Errorf("no broker %d", id)
	}
	c.brokers[id].alive, c.brokers[id].stalled = true, false
	c.eachPartition(func(p *partition) {
		if p.leader < 0 && slices.Contains(p.replicas, id) {
			c.elect(p)
		}
	})
	return nil
}

// Stall pauses or resumes a follower's fetching without killing it.
func (c *Cluster) Stall(id int, stalled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.brokers[id].stalled = stalled
}

// DropAcks makes the next n successful produce responses get lost.
func (c *Cluster) DropAcks(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dropAcks = n
}

// eachPartition visits partitions in a stable order so output is repeatable.
func (c *Cluster) eachPartition(fn func(*partition)) {
	names := make([]string, 0, len(c.topics))
	for n := range c.topics {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		for _, p := range c.topics[n] {
			fn(p)
		}
	}
}

func (c *Cluster) elect(p *partition) {
	old := p.leader
	p.leader = -1
	for _, b := range p.replicas {
		if c.brokers[b].alive && slices.Contains(p.isr, b) {
			p.leader = b
			break
		}
	}
	if p.leader < 0 && c.cfg.UncleanElect {
		for _, b := range p.replicas {
			if c.brokers[b].alive {
				p.leader, p.isr = b, []int{b}
				c.logf("%s-%d: UNCLEAN election, committed data may be lost", p.topic, p.id)
				break
			}
		}
	}
	if p.leader < 0 {
		c.logf("%s-%d: offline, waiting for a member of ISR %v", p.topic, p.id, p.isr)
		return
	}
	p.epoch++
	// The new leader keeps everything it has, including records above its old
	// high watermark, and recomputes the watermark from the new ISR.
	c.advanceHW(p)
	c.logf("%s-%d: leader %d -> %d (epoch %d), ISR %v", p.topic, p.id, old, p.leader, p.epoch, p.isr)
}

// Fetch serves a consumer from the leader, only up to the high watermark.
// A non-empty tag filters on the broker, so unwanted messages are never sent.
// next is the offset to ask for the next time.
func (c *Cluster) Fetch(topic string, id int, offset uint64, max int, tag string) (out []domain.Record, next uint64, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.partition(topic, id)
	if err != nil {
		return nil, offset, err
	}
	if p.leader < 0 {
		return nil, offset, domain.ErrOffline
	}
	lead := p.copies[p.leader]
	if start := lead.log.StartOffset(); offset < start {
		offset = start
	}
	recs, err := lead.log.Read(offset, max)
	if err != nil {
		return nil, offset, err
	}
	next = offset
	for _, r := range recs {
		if r.Offset >= lead.hw {
			break
		}
		next = r.Offset + 1
		if tag == "" || r.Tag == tag {
			out = append(out, r)
		}
	}
	return out, next, nil
}

// Describe returns metadata for every partition of a topic.
func (c *Cluster) Describe(topic string) []domain.PartitionInfo {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []domain.PartitionInfo
	for _, p := range c.topics[topic] {
		info := domain.PartitionInfo{Topic: topic, Partition: p.id, Leader: p.leader, Epoch: p.epoch,
			Replicas: slices.Clone(p.replicas), ISR: slices.Clone(p.isr), LogEnd: map[int]uint64{}}
		for b, r := range p.copies {
			info.LogEnd[b] = r.log.EndOffset()
		}
		if p.leader >= 0 {
			info.HighWatermark = p.copies[p.leader].hw
			info.Segments = p.copies[p.leader].log.Segments()
		}
		out = append(out, info)
	}
	return out
}

// Retain applies size-based retention to every replica of a topic.
func (c *Cluster) Retain(topic string, maxBytes int64) (removed int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, p := range c.topics[topic] {
		for _, r := range p.copies {
			removed += r.log.ApplyRetention(maxBytes)
		}
	}
	return removed
}

// Close releases the files.
func (c *Cluster) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, ps := range c.topics {
		for _, p := range ps {
			for _, r := range p.copies {
				r.log.Close()
			}
		}
	}
}
