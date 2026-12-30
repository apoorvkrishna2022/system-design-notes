package service

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"

	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/repository"
)

// The services depend on interfaces, so tests run on the in-memory log.
func testCluster(t *testing.T, cfg Config) *Cluster {
	t.Helper()
	if cfg.Brokers == 0 {
		cfg.Brokers = 3
	}
	if cfg.AckTimeout == 0 {
		cfg.AckTimeout = 30 * time.Millisecond
	}
	c := NewCluster(func(int, string, int) (repository.PartitionLog, error) { return &repository.MemoryLog{}, nil }, cfg)
	t.Cleanup(c.Close)
	if err := c.CreateTopic("t", 1, cfg.Brokers); err != nil {
		t.Fatal(err)
	}
	return c
}

func send(t *testing.T, p *Producer, v string) {
	t.Helper()
	if _, err := p.SendBatch("t", 0, []domain.Msg{{Value: []byte(v)}}); err != nil {
		t.Fatalf("send %s: %v", v, err)
	}
}

func values(t *testing.T, c *Cluster) string {
	t.Helper()
	recs, _, err := c.Fetch("t", 0, 0, 1000, "")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	for _, r := range recs {
		b.Write(r.Value)
		b.WriteByte(' ')
	}
	return b.String()
}

func newCoordinator(t *testing.T, c *Cluster) *Coordinator {
	t.Helper()
	topic, err := NewOffsetsTopic(c)
	if err != nil {
		t.Fatal(err)
	}
	offsets, err := repository.NewTopicOffsets(topic)
	if err != nil {
		t.Fatal(err)
	}
	return NewCoordinator(c, offsets)
}

func TestSameKeyKeepsOrder(t *testing.T) {
	c := testCluster(t, Config{})
	c.CreateTopic("k", 4, 3)
	p := NewProducer(c)
	first, _, _ := p.Send("k", "user-1", "a")
	for range 10 {
		part, _, err := p.Send("k", "user-1", "b")
		if err != nil || part != first {
			t.Fatalf("partition %d != %d (%v)", part, first, err)
		}
	}
}

func TestAcksAllSurvivesLeaderFailure(t *testing.T) {
	c := testCluster(t, Config{MinISR: 2})
	p := NewProducer(c)
	for i := range 5 {
		send(t, p, fmt.Sprint(i))
	}
	c.Kill(0)
	if got := values(t, c); got != "0 1 2 3 4 " {
		t.Fatalf("after failover: %q", got)
	}
	send(t, p, "5")
	if got := values(t, c); got != "0 1 2 3 4 5 " {
		t.Fatalf("new leader: %q", got)
	}
}

func TestAcksLeaderCanLoseData(t *testing.T) {
	c := testCluster(t, Config{})
	p := NewProducer(c)
	p.Acks = domain.AcksLeader
	c.Stall(1, true)
	c.Stall(2, true)
	send(t, p, "lost")
	if got := values(t, c); got != "" {
		t.Fatalf("uncommitted data visible to consumers: %q", got)
	}
	c.Kill(0)
	if got := values(t, c); got != "" {
		t.Fatalf("expected loss, got %q", got)
	}
}

func TestOldLeaderTruncatesDivergedLog(t *testing.T) {
	c := testCluster(t, Config{MaxLag: 100})
	p := NewProducer(c)
	p.Acks, p.Idempotent = domain.AcksLeader, false
	send(t, p, "a")
	c.Tick()
	c.Stall(1, true)
	c.Stall(2, true)
	send(t, p, "ghost1")
	send(t, p, "ghost2")
	c.Kill(0)
	c.Stall(1, false)
	c.Stall(2, false)
	p.Acks = domain.AcksAll
	send(t, p, "b")
	c.Restart(0)
	c.Tick()
	c.Tick()
	info := c.Describe("t")[0]
	if info.LogEnd[0] != 2 || len(info.ISR) != 3 {
		t.Fatalf("old leader not reconciled: %+v", info)
	}
	c.Kill(info.Leader)
	c.Kill(2)
	if got := values(t, c); got != "a b " {
		t.Fatalf("old leader serves %q", got)
	}
}

func TestMinISRAndOfflinePartition(t *testing.T) {
	c := testCluster(t, Config{MinISR: 2})
	p := NewProducer(c)
	p.Retries = 0
	send(t, p, "a")
	c.Kill(1)
	c.Kill(2)
	_, err := p.SendBatch("t", 0, []domain.Msg{{Value: []byte("b")}})
	if !errors.Is(err, domain.ErrNotEnough) {
		t.Fatalf("want ErrNotEnough, got %v", err)
	}
	c.Kill(0)
	if _, _, err := c.Fetch("t", 0, 0, 1, ""); !errors.Is(err, domain.ErrOffline) {
		t.Fatalf("want offline, got %v", err)
	}
	c.Restart(1) // not in the ISR: must not take over
	if _, err := c.Leader("t", 0); !errors.Is(err, domain.ErrOffline) {
		t.Fatalf("out-of-sync replica became leader: %v", err)
	}
	c.Restart(0)
	if got := values(t, c); got != "a " {
		t.Fatalf("got %q", got)
	}
}

func TestIdempotentRetryAcrossFailover(t *testing.T) {
	c := testCluster(t, Config{})
	p := NewProducer(c)
	send(t, p, "a")
	c.DropAcks(1)
	send(t, p, "b")
	send(t, p, "c")
	if got := values(t, c); got != "a b c " {
		t.Fatalf("got %q", got)
	}
	// The new leader learned sequence numbers from its own log.
	c.Kill(0)
	recs, _, _ := c.Fetch("t", 0, 0, 10, "")
	last := recs[2]
	off, err := c.Produce(1, "t", 0, []domain.Record{{ProducerID: last.ProducerID, Seq: last.Seq, Value: last.Value}}, domain.AcksAll)
	if err != nil || off != 2 || values(t, c) != "a b c " {
		t.Fatalf("duplicate not detected: off=%d err=%v %q", off, err, values(t, c))
	}
}

func TestRebalanceAndFencing(t *testing.T) {
	c := testCluster(t, Config{})
	c.CreateTopic("g", 6, 3)
	co := newCoordinator(t, c)
	now := time.Unix(0, 0)
	co.Now = func() time.Time { return now }
	old, _ := co.Join("grp", "g", "a")
	if err := co.Commit("grp", "a", old, 0, 7); err != nil {
		t.Fatal(err)
	}
	co.Join("grp", "g", "b")
	if err := co.Heartbeat("grp", "a"); !errors.Is(err, domain.ErrRebalancing) {
		t.Fatalf("heartbeat: %v", err)
	}
	gen, _ := co.Join("grp", "g", "a")
	seen := map[int]bool{}
	for _, id := range []string{"a", "b"} {
		a, ok := co.Assignment("grp", id)
		if !ok || len(a) != 3 {
			t.Fatalf("assignment %s %v", id, a)
		}
		for _, p := range a {
			if seen[p] {
				t.Fatal("partition assigned twice")
			}
			seen[p] = true
		}
	}
	if err := co.Commit("grp", "a", old, 0, 99); !errors.Is(err, domain.ErrStaleMember) {
		t.Fatalf("stale commit accepted: %v", err)
	}
	now = now.Add(2 * time.Second)
	co.Heartbeat("grp", "b")
	now = now.Add(2 * time.Second)
	co.Heartbeat("grp", "b") // "a" has now expired
	gen2, _ := co.Join("grp", "g", "b")
	if a, _ := co.Assignment("grp", "b"); len(a) != 6 || gen2 <= gen {
		t.Fatalf("survivor should own all: %v", a)
	}
	// A restarted coordinator reads offsets back from the replicated topic.
	if got := newCoordinator(t, c).Offset("grp", "g", 0); got != 7 {
		t.Fatalf("offset after restart: %d", got)
	}
}

func TestDeliverySemantics(t *testing.T) {
	c := testCluster(t, Config{})
	send(t, NewProducer(c), "x")
	for mode, want := range map[Semantics]int{AtMostOnce: 0, AtLeastOnce: 2, ExactlyOnce: 1} {
		repo := repository.FileLedger{Path: t.TempDir() + "/l.json"}
		var off uint64
		if err := ConsumeOne(c, "t", 0, mode, repo, &off, true); err != ErrCrash {
			t.Fatal(err)
		}
		if err := ConsumeOne(c, "t", 0, mode, repo, &off, false); err != nil {
			t.Fatal(err)
		}
		if l, _ := repo.Load(); l.Applied["x"] != want {
			t.Errorf("mode %d applied %d, want %d", mode, l.Applied["x"], want)
		}
	}
}
