// Package demo holds the narrated scenarios and the wiring they share.
package demo

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"prototypes/27-digital-wallet/internal/domain"
	"prototypes/27-digital-wallet/internal/raft"
	"prototypes/27-digital-wallet/internal/repository"
	"prototypes/27-digital-wallet/internal/service"
)

var accounts = []string{"alice", "bob", "carol", "dave", "erin"}

// NewWallets builds a 4-shard cluster with five funded accounts.
func NewWallets(rtt time.Duration) (*repository.Cluster, *service.Coordinator) {
	c := repository.NewCluster(4, rtt)
	for _, a := range accounts {
		c.Open(a, 100_00)
	}
	return c, service.NewCoordinator(c, repository.NewMemoryTxLog())
}

// HotAccount fires n concurrent $1 transfers out of one account, each to its
// own recipient, and counts successes. Only the sender's row is contended.
func HotAccount(p domain.Protocol, n int) int {
	c, co := NewWallets(time.Millisecond)
	for i := range n {
		c.Open(fmt.Sprint("shop", i), 0)
	}
	var ok atomic.Int32
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			if co.Transfer(fmt.Sprint("h", i), p, domain.Move("alice", fmt.Sprint("shop", i), 1_00)) == nil {
				ok.Add(1)
			}
		})
	}
	wg.Wait()
	return int(ok.Load())
}

func dollars(c int64) string { return fmt.Sprintf("$%.2f", float64(c)/100) } // display only

func errString(err error) string {
	if err == nil {
		return "committed"
	}
	return err.Error()
}

// Run narrates every scenario.
func Run(out io.Writer, dir string) error {
	say := func(f string, a ...any) { fmt.Fprintf(out, f+"\n", a...) }
	step := func(title string) { say("\n=== %s ===", title) }
	distributed(say, step)
	if err := eventSourcing(say, step, dir); err != nil {
		return err
	}
	return consensus(say, step)
}

type printer = func(string, ...any)

func distributed(say printer, step func(string)) {
	protocols := []domain.Protocol{domain.TwoPC, domain.TCC, domain.Saga}

	step("1. Sharding: balances live on different databases")
	c, co := NewWallets(time.Millisecond)
	for _, a := range accounts {
		say("  %-5s -> shard %d", a, c.ShardOf(a))
	}
	say("  total money in the system: %s", dollars(c.Total()))

	step("2. BAD: two independent writes, process dies in between")
	_ = c.Shard("alice").Apply("naive", "alice", -30_00)
	say("  debit done... crash before the credit. total is now %s: money vanished", dollars(c.Total()))
	c.Shard("alice").Compensate("naive", "alice")

	step("3. The same crash under 2PC, TC/C and Saga")
	for i, p := range protocols {
		co.CrashAt = service.AfterPhase1
		err := co.Transfer("crash-"+string(p), p, domain.Move("alice", "bob", 10_00))
		a, _ := c.Balance("alice")
		b, _ := c.Balance("bob")
		say("  %-4s %v -> alice %s bob %s total %s", p, err, dollars(a), dollars(b), dollars(c.Total()))
		co.CrashAt = ""
		if p == domain.TwoPC {
			say("       meanwhile another 2PC on alice: %v", co.Transfer(fmt.Sprint("other", i), p, domain.Move("alice", "carol", 1_00)))
		}
		for _, act := range co.Recover() {
			say("       recovery %s", act)
		}
		say("       after recovery total %s", dollars(c.Total()))
	}
	co.CrashAt = service.AfterDecision
	err := co.Transfer("decided", domain.TCC, domain.Move("alice", "bob", 5_00))
	say("  tcc %v AFTER logging the decision; recovery %v", err, co.Recover())

	step("4. A business failure: recipient does not exist")
	for _, p := range protocols {
		before, _ := c.Balance("alice")
		err := co.Transfer("ghost-"+string(p), p, domain.Move("alice", "nobody", 7_00))
		after, _ := c.Balance("alice")
		say("  %-4s %v | alice unchanged: %v", p, err, before == after)
	}

	step("5. Out-of-order messages: Cancel arrives before Try")
	for _, fenced := range []bool{false, true} {
		t, _ := NewWallets(0)
		var s repository.AccountShard = t.Shard("alice")
		if base, ok := s.(*repository.Shard); ok && !fenced {
			s = &repository.UnfencedShard{Shard: base}
		}
		s.Cancel("late", "alice", -50_00)
		a, _ := t.Balance("alice")
		total := t.Total()
		err := s.Try("late", "alice", -50_00)
		if !fenced {
			say("  no phase table: alice %s, total %s (cancel paid out money never taken)", dollars(a), dollars(total))
		} else {
			say("  phase table:    alice %s, late Try -> %v", dollars(a), err)
		}
	}

	step("6. Latency: one payment split to 4 recipients, 5ms per network call")
	for _, p := range protocols {
		_, l := NewWallets(5 * time.Millisecond)
		start := time.Now()
		err := l.Transfer("split", p, []domain.Leg{{Account: "alice", Delta: -40_00}, {Account: "bob", Delta: 10_00},
			{Account: "carol", Delta: 10_00}, {Account: "dave", Delta: 10_00}, {Account: "erin", Delta: 10_00}})
		say("  %-4s %-6v %s", p, time.Since(start).Round(time.Millisecond), errString(err))
	}

	step("7. Lock contention: 40 concurrent transfers out of one hot account")
	for _, p := range protocols {
		say("  %-4s %2d/40 succeeded", p, HotAccount(p, 40))
	}
}

func openLedger(logPath string, snaps repository.SnapshotRepository) (*service.Ledger, *repository.FileEventLog, int, error) {
	events, err := repository.OpenFileEventLog(logPath)
	if err != nil {
		return nil, nil, 0, err
	}
	led, replayed, err := service.NewLedger(events, snaps)
	return led, events, replayed, err
}

func eventSourcing(say printer, step func(string), dir string) error {
	step("8. Event sourcing: commands -> events -> state")
	logPath := filepath.Join(dir, "events.log")
	snaps := repository.FileSnapshots{Path: filepath.Join(dir, "snapshot.json")}
	led, events, _, err := openLedger(logPath, snaps)
	if err != nil {
		return err
	}
	view := service.NewReadModel(2 * time.Millisecond)
	led.Subscribe(view)
	errs, err := led.Execute(
		domain.Command{TxID: "d1", To: "alice", Amount: 100_00},
		domain.Command{TxID: "t1", From: "alice", To: "bob", Amount: 30_00},
		domain.Command{TxID: "t2", From: "bob", To: "carol", Amount: 90_00},
		domain.Command{TxID: "t1", From: "alice", To: "bob", Amount: 30_00},
	)
	if err != nil {
		return err
	}
	say("  deposit, transfer, overdraft, retried transfer -> errors %v", errs)
	say("  events stored: %d (rejected and duplicate commands leave none)", len(events.All()))

	step("9. CQRS: the read model lags, then pushes a notification")
	_, seq, _ := view.Query("bob")
	written, _ := led.Fingerprint()
	say("  right after the write the view has applied %d/%d events", seq, written)
	<-view.Wait("t1")
	bal, seq, stmt := view.Query("bob")
	say("  pushed 't1 applied': bob %s at seq %d, %d statement line(s)", dollars(bal), seq, len(stmt))

	step("10. Audit, snapshot and crash recovery")
	view.Close()
	// A fresh ledger without the slow follower for the bulk load.
	led, _, err = service.NewLedger(events, snaps)
	if err != nil {
		return err
	}
	cmds := make([]domain.Command, 20000)
	rng := rand.New(rand.NewPCG(7, 7))
	names := []string{"alice", "bob", "carol"}
	for i := range cmds {
		a := rng.IntN(3)
		cmds[i] = domain.Command{TxID: fmt.Sprint("r", i), From: names[a], To: names[(a+1)%3], Amount: 1 + rng.Int64N(50)}
	}
	if _, err := led.Execute(cmds[:19000]...); err != nil {
		return err
	}
	if err := led.Snapshot(); err != nil {
		return err
	}
	if _, err := led.Execute(cmds[19000:]...); err != nil {
		return err
	}
	say("  alice after event 1: %s, after event 2: %s (replayed from history)",
		dollars(led.BalanceAt("alice", 1)), dollars(led.BalanceAt("alice", 2)))
	_, want := led.Fingerprint()
	if err := events.Close(); err != nil {
		return err
	}
	for _, s := range []repository.SnapshotRepository{repository.NoSnapshots{}, snaps} {
		start := time.Now()
		r, f, n, err := openLedger(logPath, s)
		if err != nil {
			return err
		}
		took := time.Since(start)
		_, got := r.Fingerprint()
		say("  restart replaying %5d events (%T): %v, state identical: %v", n, s, took.Round(time.Millisecond), got == want)
		if err := f.Close(); err != nil {
			return err
		}
	}
	say("  (similar times here: the snapshot stores every tx id and the whole log is still read;")
	say("   snapshots pay off when history is far larger than the state)")

	step("11. Why events must be deterministic")
	for _, recorded := range []bool{false, true} {
		quote := func() int64 { return rand.Int64N(1000) } // e.g. a fee from an external service
		saved := quote()
		live := 100_00 - saved
		replay := 100_00 - saved // the event carries the value
		if !recorded {
			replay = 100_00 - quote() // the handler asks again during replay
		}
		say("  external value recorded in the event=%-5v live %s, replay %s", recorded, dollars(live), dollars(replay))
	}

	step("12. Group commit: fsync is the cost")
	for _, size := range []int{1, 100} {
		l, f, _, err := openLedger(filepath.Join(dir, fmt.Sprint("gc", size)), repository.NoSnapshots{})
		if err != nil {
			return err
		}
		const n = 200
		start := time.Now()
		for i := 0; i < n; i += size {
			var b []domain.Command
			for j := i; j < min(n, i+size); j++ {
				b = append(b, domain.Command{TxID: fmt.Sprint(j), To: "x", Amount: 1})
			}
			if _, err := l.Execute(b...); err != nil {
				return err
			}
		}
		say("  %d events, %3d per fsync: %v", n, size, time.Since(start).Round(100*time.Microsecond))
		if err := f.Close(); err != nil {
			return err
		}
	}
	return nil
}

func consensus(say printer, step func(string)) error {
	step("13. Raft: replicate the log so a dead node loses nothing")
	g := raft.New(3)
	say("  node0 elected: %v", g.Elect(0))
	say("  deposit: %s", errString(g.Propose(0, domain.Command{TxID: "d", To: "alice", Amount: 100_00})))
	g.Nodes[2].Up = false
	say("  node2 down, transfer (2/3 alive): %s", errString(g.Propose(0, domain.Command{TxID: "t", From: "alice", To: "bob", Amount: 25_00})))
	g.Nodes[1].Up = false
	say("  node1 down too (1/3 alive): %s", errString(g.Propose(0, domain.Command{TxID: "u", From: "alice", To: "bob", Amount: 1_00})))
	g.Nodes[0].Up, g.Nodes[1].Up, g.Nodes[2].Up = false, true, true
	say("  leader dies. stale node2 stands: elected=%v (its log misses committed entries)", g.Elect(2))
	say("  node1 stands: elected=%v", g.Elect(1))
	g.Nodes[0].Up = true
	say("  old leader returns and tries to write: %s", errString(g.Propose(0, domain.Command{TxID: "z", From: "alice", To: "bob", Amount: 1_00})))
	if !g.Elect(1) {
		return errors.New("re-election failed")
	}
	for _, n := range g.Nodes {
		say("  node%d term %d: alice %s bob %s", n.ID, n.Term, dollars(n.State.Balances["alice"]), dollars(n.State.Balances["bob"]))
	}
	return nil
}
