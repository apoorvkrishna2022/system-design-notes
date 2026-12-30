package service

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/repository"
)

// The group coordinator decides which consumer in a group owns which partition
// and remembers how far the group has read. Rules that follow from the chapter:
//   - one partition belongs to at most one member (keeps order);
//   - members prove they are alive with heartbeats;
//   - every change of membership starts a new GENERATION. Commits from an older
//     generation are refused, so a "zombie" consumer that froze and woke up
//     again cannot overwrite the new owner's progress.

const offsetsTopic = "__offsets"

// Assignor splits partitions among members (both sorted). In Kafka's classic
// protocol one member, the group leader, runs it.
type Assignor func(members []string, partitions int) map[string][]int

// RangeAssignor hands each member a contiguous block.
func RangeAssignor(members []string, partitions int) map[string][]int {
	out := map[string][]int{}
	next := 0
	for i, m := range members {
		n := partitions / len(members)
		if i < partitions%len(members) {
			n++
		}
		out[m] = []int{}
		for range n {
			out[m] = append(out[m], next)
			next++
		}
	}
	return out
}

// RoundRobinAssignor deals partitions out like cards.
func RoundRobinAssignor(members []string, partitions int) map[string][]int {
	out := map[string][]int{}
	for _, m := range members {
		out[m] = []int{}
	}
	for p := range partitions {
		m := members[p%len(members)]
		out[m] = append(out[m], p)
	}
	return out
}

type member struct {
	lastSeen   time.Time
	generation int // the generation this member has joined
}

type group struct {
	topic      string
	generation int
	members    map[string]*member
	assignment map[string][]int // nil while waiting for members to rejoin
}

// Coordinator serves all groups. It is safe for concurrent use.
type Coordinator struct {
	mu       sync.Mutex
	c        *Cluster
	groups   map[string]*group
	offsets  repository.OffsetRepository
	Assignor Assignor
	Timeout  time.Duration // no heartbeat for this long = dead
	Now      func() time.Time
}

func NewCoordinator(c *Cluster, offsets repository.OffsetRepository) *Coordinator {
	return &Coordinator{c: c, groups: map[string]*group{}, offsets: offsets,
		Assignor: RangeAssignor, Timeout: 3 * time.Second, Now: time.Now}
}

// OffsetsTopic adapts an internal replicated topic to repository.Topic.
type OffsetsTopic struct {
	c        *Cluster
	producer *Producer
}

// NewOffsetsTopic creates the internal topic if it does not exist yet.
func NewOffsetsTopic(c *Cluster) (*OffsetsTopic, error) {
	if c.Partitions(offsetsTopic) == 0 {
		if err := c.CreateTopic(offsetsTopic, 1, min(3, len(c.brokers))); err != nil {
			return nil, err
		}
	}
	return &OffsetsTopic{c, NewProducer(c)}, nil
}

// Publish writes with acks=all.
func (t *OffsetsTopic) Publish(key string, value []byte) error {
	_, err := t.producer.SendBatch(offsetsTopic, 0, []domain.Msg{{Key: key, Value: value}})
	return err
}

// Scan replays all committed records.
func (t *OffsetsTopic) Scan(fn func(key string, value []byte)) error {
	for off := uint64(0); ; {
		recs, next, err := t.c.Fetch(offsetsTopic, 0, off, 1000, "")
		if err != nil || next == off {
			return err
		}
		for _, r := range recs {
			fn(r.Key, r.Value)
		}
		off = next
	}
}

// Join adds a member (or re-joins after a rebalance signal) and returns the
// generation. The assignment appears once EVERY member has joined it.
func (co *Coordinator) Join(groupID, topic, id string) (int, error) {
	co.mu.Lock()
	defer co.mu.Unlock()
	if co.c.Partitions(topic) == 0 {
		return 0, fmt.Errorf("%w: %s", domain.ErrUnknownTopic, topic)
	}
	g := co.groups[groupID]
	if g == nil {
		g = &group{topic: topic, members: map[string]*member{}}
		co.groups[groupID] = g
	}
	if g.topic != topic {
		return 0, fmt.Errorf("group %s already consumes %s", groupID, g.topic)
	}
	m := g.members[id]
	if m == nil {
		m = &member{}
		g.members[id] = m
		co.startRebalance(g)
	}
	m.lastSeen, m.generation = co.Now(), g.generation
	co.tryAssign(g)
	return g.generation, nil
}

// Leave removes a member gracefully.
func (co *Coordinator) Leave(groupID, id string) {
	co.mu.Lock()
	defer co.mu.Unlock()
	if g := co.groups[groupID]; g != nil && g.members[id] != nil {
		delete(g.members, id)
		co.startRebalance(g)
		co.tryAssign(g)
	}
}

// Heartbeat keeps a member alive and tells it when it has to rejoin.
func (co *Coordinator) Heartbeat(groupID, id string) error {
	co.mu.Lock()
	defer co.mu.Unlock()
	co.expire()
	g := co.groups[groupID]
	if g == nil || g.members[id] == nil {
		return domain.ErrStaleMember
	}
	m := g.members[id]
	m.lastSeen = co.Now()
	if m.generation != g.generation || g.assignment == nil {
		return domain.ErrRebalancing
	}
	return nil
}

// Expire drops members whose heartbeats stopped.
func (co *Coordinator) Expire() {
	co.mu.Lock()
	defer co.mu.Unlock()
	co.expire()
}

func (co *Coordinator) expire() {
	for _, g := range co.groups {
		changed := false
		for id, m := range g.members {
			if co.Now().Sub(m.lastSeen) > co.Timeout {
				delete(g.members, id)
				changed = true
			}
		}
		if changed {
			co.startRebalance(g)
			co.tryAssign(g)
		}
	}
}

// This is an "eager" rebalance: everyone stops until the new plan exists.
func (co *Coordinator) startRebalance(g *group) {
	g.generation++
	g.assignment = nil
}

func (co *Coordinator) tryAssign(g *group) {
	if g.assignment != nil || len(g.members) == 0 {
		return
	}
	var ids []string
	for id, m := range g.members {
		if m.generation != g.generation {
			return // still waiting for this one to rejoin
		}
		ids = append(ids, id)
	}
	slices.Sort(ids) // ids[0] acts as group leader
	g.assignment = co.Assignor(ids, co.c.Partitions(g.topic))
}

// Assignment returns a member's partitions for the current generation.
func (co *Coordinator) Assignment(groupID, id string) ([]int, bool) {
	co.mu.Lock()
	defer co.mu.Unlock()
	g := co.groups[groupID]
	if g == nil || g.assignment == nil {
		return nil, false
	}
	a, ok := g.assignment[id]
	return a, ok
}

// Offset returns the next offset the group should read for each partition.
func (co *Coordinator) Offset(groupID, topic string, partition int) uint64 {
	co.mu.Lock()
	defer co.mu.Unlock()
	return co.offsets.Get(offsetKey(groupID, topic, partition))
}

// Commit stores progress, but only from the current owner of the partition.
func (co *Coordinator) Commit(groupID, id string, generation, partition int, next uint64) error {
	co.mu.Lock()
	defer co.mu.Unlock()
	g := co.groups[groupID]
	if g == nil || g.members[id] == nil || generation != g.generation || !slices.Contains(g.assignment[id], partition) {
		return domain.ErrStaleMember
	}
	return co.offsets.Put(offsetKey(groupID, g.topic, partition), next)
}

func offsetKey(group, topic string, partition int) string {
	return strings.Join([]string{group, topic, strconv.Itoa(partition)}, "/")
}
