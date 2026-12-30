package demo

import (
	"bufio"
	"fmt"
	"net"
	"path/filepath"
	"runtime"
	"slices"
	"time"

	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/fix"
	"prototypes/28-stock-exchange/internal/repository"
	"prototypes/28-stock-exchange/internal/ring"
	"prototypes/28-stock-exchange/internal/transport"
)

// measure times log append + matching for each command individually.
func measure(log repository.CommandLog, cmds []domain.Command) (string, error) {
	core := NewCore(repository.NewLinkedBook)
	d := make([]time.Duration, len(cmds))
	start := time.Now()
	for i, c := range cmds {
		t := time.Now()
		if err := log.Append(c); err != nil {
			return "", err
		}
		if _, err := core.Apply(c); err != nil {
			return "", err
		}
		d[i] = time.Since(t)
	}
	total := time.Since(start)
	slices.Sort(d)
	at := func(q float64) time.Duration { return d[min(len(d)-1, int(q*float64(len(d))))] }
	return fmt.Sprintf("p50 %8v  p99 %8v  p99.9 %8v  max %8v  (%7.0f cmds/s over %d)",
		at(.5), at(.99), at(.999), d[len(d)-1], float64(len(d))/total.Seconds(), len(d)), errIfEmpty(d)
}

func errIfEmpty(d []time.Duration) error {
	if len(d) == 0 {
		return fmt.Errorf("nothing measured")
	}
	return nil
}

func latency(say printer, step func(string), dir string) error {
	step("6. Latency of one command inside the engine (this machine, this run)")
	cmds := Workload(100_000, 9)
	mm, err := repository.OpenMmapLog(filepath.Join(dir, "lat.mmap"), len(cmds))
	if err != nil {
		return err
	}
	fs, err := repository.OpenFsyncLog(filepath.Join(dir, "lat.fsync"))
	if err != nil {
		return err
	}
	for _, c := range []struct {
		name string
		log  repository.CommandLog
		n    int
	}{{"no log", &repository.MemoryLog{}, len(cmds)}, {"mmap log", mm, len(cmds)}, {"fsync/cmd", fs, 200}} {
		runtime.GC()
		line, err := measure(c.log, cmds[:c.n])
		if err != nil {
			return err
		}
		say("  %-9s %s", c.name, line)
		if err := c.log.Close(); err != nil {
			return err
		}
	}
	say("  Not included: network, gateway, market data. Tails include Go's garbage collector")
	say("  and OS scheduling; an OS timer cannot resolve much below ~50ns.")
	return nil
}

func dataStructures(say printer, step func(string), _ string) error {
	step("7. Order book: linked lists + id map vs a plain sorted slice")
	const resting, cancels = 50_000, 2000
	for _, impl := range []struct {
		name string
		make func() repository.Book
	}{{"LinkedBook", repository.NewLinkedBook}, {"SliceBook", repository.NewSliceBook}} {
		b := impl.make()
		for i := 1; i <= resting; i++ {
			b.Add(domain.Order{ID: uint64(i), Side: domain.Buy, Price: int64(1000 + i%100), Qty: 10})
		}
		start := time.Now()
		for i := range cancels {
			b.Reduce(uint64(1+(i*7919)%resting), 10)
		}
		say("  %-10s %d cancels among %d resting orders: %8v each", impl.name, cancels, resting,
			time.Since(start)/cancels)
	}

	step("8. Handing commands from gateway to engine thread")
	const n = 300_000
	r := ring.New[int](12)
	start := time.Now()
	done := make(chan int)
	go func() {
		sum := 0
		for got := 0; got < n; {
			if v, ok := r.Pop(); ok {
				sum, got = sum+v, got+1
			} else {
				runtime.Gosched()
			}
		}
		done <- sum
	}()
	for i := range n {
		for !r.Push(i) {
			runtime.Gosched()
		}
	}
	if sum := <-done; sum != n*(n-1)/2 {
		return fmt.Errorf("ring lost messages")
	}
	ringTime := time.Since(start)
	ch := make(chan int, 1<<12)
	start = time.Now()
	go func() {
		for range ch {
		}
		done <- 0
	}()
	for i := range n {
		ch <- i
	}
	close(ch)
	<-done
	say("  %d messages: lock-free ring %v per message, Go channel %v", n, ringTime/n, time.Since(start)/n)
	say("  (the ring pays off with a busy-spinning consumer on its own core; Go cannot pin cores)")
	return nil
}

func fixGateway(say printer, step func(string), _ string) error {
	step("9. FIX-style gateway over TCP")
	w, err := NewWorld(&repository.MemoryLog{}, virtualClock())
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer l.Close()
	go func() { _ = transport.ServeFIX(l, w.Exchange) }()
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		return err
	}
	defer conn.Close()
	r := bufio.NewReader(conn)
	for _, m := range [][3]string{{"ana", "2", "c1"}, {"ben", "1", "c2"}} {
		msg := fix.Encode([]fix.Field{{Tag: 35, Value: "D"}, {Tag: 49, Value: m[0]}, {Tag: 11, Value: m[2]},
			{Tag: 55, Value: Symbol}, {Tag: 54, Value: m[1]}, {Tag: 38, Value: "5"}, {Tag: 44, Value: "10000"}})
		say("  -> %q", msg)
		if _, err := conn.Write(msg); err != nil {
			return err
		}
		reply, err := fix.Read(r)
		if err != nil {
			return err
		}
		say("  <- ExecutionReport ClOrdID=%s order=%s ExecType=%s qty=%s price=%s", reply[11], reply[37], reply[150], reply[38], reply[44])
	}
	return nil
}
