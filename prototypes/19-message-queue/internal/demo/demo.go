// Package demo tells the story of chapter 19 with a running broker.
package demo

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"prototypes/19-message-queue/internal/codec"
	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/repository"
	"prototypes/19-message-queue/internal/service"
	"prototypes/19-message-queue/internal/timewheel"
	"prototypes/19-message-queue/internal/transport"
)

type narrator struct {
	w io.Writer
	c *service.Cluster
}

func (n narrator) say(format string, args ...any) { fmt.Fprintf(n.w, "  "+format+"\n", args...) }
func (n narrator) title(s string)                 { fmt.Fprintf(n.w, "\n=== %s ===\n", s) }
func (n narrator) events(prefix string) {
	for _, e := range n.c.DrainEvents() {
		if strings.HasPrefix(e, prefix) || strings.Contains(e, "from "+prefix) {
			n.say("[controller] %s", e)
		}
	}
}

// Run plays every scenario, using dir for the broker files.
func Run(w io.Writer, dir string) error {
	logs := func(broker int, topic string, partition int) (repository.PartitionLog, error) {
		path := filepath.Join(dir, "cluster", fmt.Sprintf("broker-%d", broker), fmt.Sprintf("%s-%d", topic, partition))
		return repository.OpenFileLog(path, 600, false) // tiny segments, so rolling is visible
	}
	c := service.NewCluster(logs, service.Config{Brokers: 3, MinISR: 2, AckTimeout: 40 * time.Millisecond})
	defer c.Close()
	n := narrator{w, c}
	for _, step := range []func(narrator, string) error{demoLog, demoGroups, demoReplication, demoDelivery, demoExtras, demoBatching} {
		if err := step(n, dir); err != nil {
			return err
		}
	}
	return nil
}

func demoLog(n narrator, dir string) error {
	n.title("1. Partitioned append-only log")
	c := n.c
	if err := c.CreateTopic("orders", 3, 3); err != nil {
		return err
	}
	p := service.NewProducer(c)
	for i := range 12 {
		user := []string{"asha", "ben", "chen", "divya"}[i%4]
		part, off, err := p.Send("orders", user, fmt.Sprintf("order-%02d", i))
		if err != nil {
			return err
		}
		if i < 6 {
			n.say("key=%-5s -> partition %d offset %d", user, part, off)
		}
	}
	for part := range 3 {
		recs, _, err := c.Fetch("orders", part, 0, 100, "")
		if err != nil {
			return err
		}
		var vals []string
		for _, r := range recs {
			vals = append(vals, r.Key+":"+string(r.Value))
		}
		n.say("partition %d holds %v", part, vals)
	}
	n.say("Same key, same partition, so order is kept per key (not across partitions).")
	for _, info := range c.Describe("orders") {
		n.say("partition %d: leader=broker %d replicas=%v segments=%d", info.Partition, info.Leader, info.Replicas, info.Segments)
	}

	// Crash recovery: a half-written record at the end of a segment.
	lg, err := repository.OpenFileLog(filepath.Join(dir, "torn"), 1<<20, false)
	if err != nil {
		return err
	}
	if err := lg.Append([]domain.Record{{Offset: 0, Value: []byte("safe")}}); err != nil {
		return err
	}
	name := lg.ActiveFile()
	lg.Close()
	f, err := os.OpenFile(name, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	half := codec.Append(nil, domain.Record{Offset: 1, Value: []byte("interrupted by power cut")})
	f.Write(half[:len(half)/2])
	f.Close()
	lg, err = repository.OpenFileLog(filepath.Join(dir, "torn"), 1<<20, false)
	if err != nil {
		return err
	}
	defer lg.Close()
	n.say("Crash mid-write: reopening cut %d garbage bytes (CRC check), %d good record(s) remain.", lg.Recovered(), lg.EndOffset())
	return nil
}

func demoGroups(n narrator, _ string) error {
	n.title("2. Consumer groups and rebalancing")
	topic, err := service.NewOffsetsTopic(n.c)
	if err != nil {
		return err
	}
	offsets, err := repository.NewTopicOffsets(topic)
	if err != nil {
		return err
	}
	co := service.NewCoordinator(n.c, offsets)
	clock := time.Unix(1000, 0)
	co.Now = func() time.Time { return clock }
	join := func(ids ...string) int {
		gen := 0
		for _, id := range ids {
			gen, _ = co.Join("billing", "orders", id)
		}
		return gen
	}
	show := func(gen int, ids ...string) {
		var parts []string
		for _, id := range ids {
			a, _ := co.Assignment("billing", id)
			parts = append(parts, fmt.Sprintf("%s=%v", id, a))
		}
		n.say("generation %d: %s", gen, strings.Join(parts, " "))
	}
	gen := join("c1")
	show(gen, "c1")
	join("c2")
	n.say("c2 joins. c1's next heartbeat says: %v", co.Heartbeat("billing", "c1"))
	gen = join("c1", "c2")
	show(gen, "c1", "c2")
	join("c3", "c4")
	gen = join("c1", "c2", "c3", "c4")
	show(gen, "c1", "c2", "c3", "c4")
	n.say("4 consumers, 3 partitions: one member is idle. Partitions cap the parallelism.")

	a, _ := co.Assignment("billing", "c1")
	oldGen := gen
	if err := co.Commit("billing", "c1", gen, a[0], 2); err != nil {
		return err
	}
	n.say("c1 commits offset 2 for partition %d, then freezes (long GC pause)...", a[0])
	for range 4 {
		clock = clock.Add(time.Second)
		for _, id := range []string{"c2", "c3", "c4"} {
			co.Heartbeat("billing", id)
		}
	}
	gen = join("c2", "c3", "c4")
	show(gen, "c2", "c3", "c4")
	n.say("c1 wakes up and commits offset 99: %v  (zombie fenced by generation)", co.Commit("billing", "c1", oldGen, a[0], 99))
	n.say("new owner resumes partition %d at committed offset %d", a[0], co.Offset("billing", "orders", a[0]))
	for _, s := range []struct {
		name string
		fn   service.Assignor
	}{{"range", service.RangeAssignor}, {"round-robin", service.RoundRobinAssignor}} {
		n.say("%-11s assignor, 2 members / 5 partitions: %v", s.name, s.fn([]string{"a", "b"}, 5))
	}
	return nil
}

func demoReplication(n narrator, _ string) error {
	n.title("3. Replication, ISR, ack levels and broker failure")
	c := n.c
	for _, t := range []string{"pay-acks1", "pay-acksall"} {
		if err := c.CreateTopic(t, 1, 3); err != nil {
			return err
		}
	}
	info := func(t string) domain.PartitionInfo { return c.Describe(t)[0] }
	committed := func(t string) int {
		recs, _, _ := c.Fetch(t, 0, 0, 100, "")
		return len(recs)
	}

	for _, tc := range []struct {
		topic string
		acks  domain.Acks
		label string
	}{{"pay-acks1", domain.AcksLeader, "acks=1"}, {"pay-acksall", domain.AcksAll, "acks=all"}} {
		p := service.NewProducer(c)
		p.Acks, p.Retries = tc.acks, 0
		acked := 0
		if _, err := p.SendBatch(tc.topic, 0, []domain.Msg{{Value: []byte("m0")}}); err == nil {
			acked++
		}
		c.Tick()
		c.Tick()
		c.Stall(1, true)
		c.Stall(2, true)
		var lastErr error
		for i := 1; i <= 3; i++ {
			if _, err := p.SendBatch(tc.topic, 0, []domain.Msg{{Value: fmt.Appendf(nil, "m%d", i)}}); err == nil {
				acked++
			} else {
				lastErr = err
				break // an idempotent producer must not skip ahead
			}
		}
		n.say("--- %s: followers slow, leader is broker %d ---", tc.label, info(tc.topic).Leader)
		n.say("producer got %d acks (last error: %v), log ends %v", acked, lastErr, info(tc.topic).LogEnd)
		c.Kill(0)
		c.Stall(1, false)
		c.Stall(2, false)
		c.Tick()
		n.events(tc.topic)
		survived := committed(tc.topic)
		n.say("after failover: %d readable; acked=%d, so LOST acked messages = %d", survived, acked, max(0, acked-survived))
		c.Restart(0)
		c.Tick()
		c.Tick()
		n.events(tc.topic)
	}

	n.say("--- slow follower is dropped from the ISR; min.insync.replicas guards acks=all ---")
	p := service.NewProducer(c)
	p.Retries = 0
	leader := info("pay-acksall").Leader
	others := slices.DeleteFunc([]int{0, 1, 2}, func(b int) bool { return b == leader })
	c.Stall(others[0], true)
	var batch []domain.Msg
	for range 8 {
		batch = append(batch, domain.Msg{Value: []byte("x")})
	}
	_, err := p.SendBatch("pay-acksall", 0, batch)
	n.events("pay-acksall")
	n.say("write with one replica lagging: err=%v (2 in-sync copies are enough)", err)
	c.Stall(others[1], true)
	_, err = p.SendBatch("pay-acksall", 0, batch) // shrinks the ISR to the leader
	_, err2 := p.SendBatch("pay-acksall", 0, []domain.Msg{{Value: []byte("y")}})
	n.events("pay-acksall")
	n.say("write with both lagging: %v", err)
	n.say("next write: %v  (refuse rather than keep only one copy)", err2)
	c.Stall(others[0], false)
	c.Stall(others[1], false)
	c.Tick()
	n.events("pay-acksall")
	return nil
}

func demoDelivery(n narrator, dir string) error {
	n.title("4. Delivery semantics: retries and consumer crashes")
	c := n.c
	for i, idem := range []bool{false, true} {
		topic := fmt.Sprintf("retry-%d", i)
		if err := c.CreateTopic(topic, 1, 3); err != nil {
			return err
		}
		p := service.NewProducer(c)
		p.Idempotent = idem
		c.DropAcks(1)
		if _, err := p.SendBatch(topic, 0, []domain.Msg{{Value: []byte("charge $10")}}); err != nil {
			return err
		}
		recs, _, err := c.Fetch(topic, 0, 0, 10, "")
		if err != nil {
			return err
		}
		n.say("producer retries after a lost ack, idempotent=%-5v -> %d copies in the log", idem, len(recs))
	}
	if err := c.CreateTopic("payments", 1, 3); err != nil {
		return err
	}
	p := service.NewProducer(c)
	for i := range 5 {
		if _, err := p.SendBatch("payments", 0, []domain.Msg{{Value: fmt.Appendf(nil, "pay-%d", i)}}); err != nil {
			return err
		}
	}
	for _, m := range []struct {
		mode service.Semantics
		name string
	}{{service.AtMostOnce, "at-most-once"}, {service.AtLeastOnce, "at-least-once"}, {service.ExactlyOnce, "exactly-once"}} {
		repo := repository.FileLedger{Path: filepath.Join(dir, m.name+".json")}
		var offset uint64
		for i := range 8 {
			// The third message handled crashes between the two steps. All
			// state is reloaded from disk on every call, like a restart.
			err := service.ConsumeOne(c, "payments", 0, m.mode, repo, &offset, i == 2)
			if err != nil && err != service.ErrCrash {
				return err
			}
		}
		ledger, err := repo.Load()
		if err != nil {
			return err
		}
		lost, dup := 0, 0
		for i := range 5 {
			switch k := ledger.Applied[fmt.Sprintf("pay-%d", i)]; {
			case k == 0:
				lost++
			case k > 1:
				dup += k - 1
			}
		}
		n.say("%-13s 5 payments, one crash -> lost=%d applied-twice=%d", m.name, lost, dup)
	}
	return nil
}

func demoExtras(n narrator, _ string) error {
	n.title("5. Retention, tag filtering, delayed messages")
	c := n.c
	if err := c.CreateTopic("events", 1, 3); err != nil {
		return err
	}
	p := service.NewProducer(c)
	for i := range 40 {
		tag := "view"
		if i%10 == 0 {
			tag = "purchase"
		}
		if _, err := p.SendBatch("events", 0, []domain.Msg{{Tag: tag, Value: make([]byte, 40)}}); err != nil {
			return err
		}
	}
	all, _, _ := c.Fetch("events", 0, 0, 100, "")
	some, _, _ := c.Fetch("events", 0, 0, 100, "purchase")
	n.say("broker-side filter: %d stored, %d sent to a 'purchase' subscriber", len(all), len(some))
	before := c.Describe("events")[0].Segments
	removed := c.Retain("events", 1500)
	recs, _, _ := c.Fetch("events", 0, 0, 1, "")
	n.say("retention: %d segments per replica, %d old segment files deleted across 3 replicas; earliest offset is now %d", before, removed, recs[0].Offset)

	wheel := timewheel.New(10, 3) // 1 tick = 1 second in this story
	var fired []string
	for _, d := range []int64{3, 45, 30 * 60 / 2} {
		wheel.Schedule(d, func() {
			fired = append(fired, fmt.Sprintf("t=%ds", wheel.Now()))
			p.SendBatch("events", 0, []domain.Msg{{Tag: "delayed", Value: []byte("check payment status")}})
		})
	}
	wheel.Advance(1000)
	n.say("timing wheel: messages delayed 3s, 45s, 900s were published at %v", fired)
	return nil
}

func demoBatching(n narrator, _ string) error {
	n.title("6. Batching, measured over real TCP")
	c := n.c
	if err := c.CreateTopic("bench", 1, 1); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()
	go transport.ServeTCP(ln, c)
	cl, err := transport.Dial(ln.Addr().String())
	if err != nil {
		return err
	}
	defer cl.Close()
	var res []batchResult
	for _, size := range []int{1, 10, 100} {
		r, err := measureBatching(cl, "bench", size, 3000)
		if err != nil {
			return err
		}
		res = append(res, r)
		n.say("batch=%-4d throughput=%9.0f msg/s   avg latency at 5k msg/s=%v", r.Size, r.PerSecond, r.AvgLatency.Round(10*time.Microsecond))
	}
	best := slices.MaxFunc(res, func(a, b batchResult) int { return int(a.PerSecond - b.PerSecond) })
	n.say("batch=%d moved %.0fx more messages than batch=1, but a trickle waits for the batch to fill.", best.Size, best.PerSecond/res[0].PerSecond)
	return nil
}
