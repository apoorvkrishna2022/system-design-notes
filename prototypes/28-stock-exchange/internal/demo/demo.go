package demo

import (
	"fmt"
	"io"
	"slices"
	"time"

	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/marketdata"
	"prototypes/28-stock-exchange/internal/repository"
)

type printer = func(string, ...any)

func usd(c int64) string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

// Run narrates every scenario, using dir for log files.
func Run(out io.Writer, dir string) error {
	say := func(f string, a ...any) { fmt.Fprintf(out, f+"\n", a...) }
	step := func(title string) { say("\n=== %s ===", title) }
	for _, scenario := range []func(printer, func(string), string) error{
		matching, marketData, determinism, failover, latency, dataStructures, fixGateway,
	} {
		if err := scenario(say, step, dir); err != nil {
			return err
		}
	}
	return nil
}

// virtualClock advances 20 seconds per command so candles are visible.
func virtualClock() func() int64 {
	var now int64
	return func() int64 { now += int64(20 * time.Second); return now }
}

func order(user string, side domain.Side, qty, price int64) domain.Command {
	return domain.Command{Type: domain.NewOrder, User: user, Symbol: Symbol, Side: side, Qty: qty, Price: price}
}

func submit(say printer, w *World, c domain.Command) (domain.Command, error) {
	c, events, err := w.Exchange.Submit(c)
	if err != nil {
		return c, err
	}
	for _, e := range events {
		switch e.Type {
		case domain.Traded:
			say("    #%d trade %d @ %s: %s(order %d) with resting %s(order %d)", c.Seq, e.Qty, usd(e.Price), e.User, e.OrderID, e.MUser, e.Maker)
		case domain.Rejected:
			say("    #%d %s rejected: %s", c.Seq, e.User, e.Reason)
		default:
			say("    #%d %s %s %s %d @ %s", c.Seq, e.User, e.Type, e.Side, e.Qty, usd(e.Price))
		}
	}
	return c, nil
}

func showBook(say printer, w *World) {
	w.Exchange.View(func(c coreView) {
		for _, side := range []domain.Side{domain.Sell, domain.Buy} {
			for i, o := range c.Book(Symbol).Orders(side) {
				say("      %-4s #%d in line: %s x %-3d order %d (%s)", o.Side, i+1, usd(o.Price), o.Qty, o.ID, o.User)
			}
		}
	})
}

func matching(say printer, step func(string), _ string) error {
	step("1. Matching with price-time priority")
	w, err := NewWorld(&repository.MemoryLog{}, virtualClock())
	if err != nil {
		return err
	}
	for _, c := range []domain.Command{
		order("ana", domain.Sell, 50, 101_00), order("ben", domain.Sell, 30, 100_00),
		order("cho", domain.Sell, 40, 100_00), order("dev", domain.Buy, 20, 99_00),
	} {
		if _, err := submit(say, w, c); err != nil {
			return err
		}
	}
	say("  L3 book (each queue position):")
	showBook(say, w)
	say("  eli buys 90 @ $101.00: cheapest first; at $100 ben before cho (he was first)")
	if _, err := submit(say, w, order("eli", domain.Buy, 90, 101_00)); err != nil {
		return err
	}

	step("2. Risk checks and withheld funds")
	w.Exchange.View(func(c coreView) { c.Fund("pat", 1_000_00, Symbol, 10); c.DailyLimit = 500 })
	var resting domain.Command
	say("  pat has $1000.00 and 10 shares; daily limit 500 shares")
	for i, c := range []domain.Command{
		order("pat", domain.Buy, 8, 100_00), order("pat", domain.Buy, 8, 100_00),
		order("pat", domain.Sell, 11, 120_00), order("pat", domain.Buy, 600, 1_00),
	} {
		got, err := submit(say, w, c)
		if err != nil {
			return err
		}
		if i == 0 {
			resting = got
		}
	}
	say("  cancel the first order, then retry the second")
	for _, c := range []domain.Command{
		{Type: domain.CancelOrder, User: "pat", Symbol: Symbol, OrderID: resting.Seq},
		order("pat", domain.Buy, 8, 100_00),
	} {
		if _, err := submit(say, w, c); err != nil {
			return err
		}
	}
	return nil
}

func marketData(say printer, step func(string), _ string) error {
	step("3. Market data: rebuilt from the execution stream, over a lossy feed")
	w, err := NewWorld(&repository.MemoryLog{}, virtualClock())
	if err != nil {
		return err
	}
	good := &marketdata.Subscriber{}
	lossy := &marketdata.Subscriber{Lose: func(seq uint64) bool { return seq%7 == 3 }}
	w.Data.Feed.Subscribe(good)
	w.Data.Feed.Subscribe(lossy)
	for _, c := range Workload(400, 3) {
		if _, _, err := w.Exchange.Submit(c); err != nil {
			return err
		}
	}
	say("  before the heartbeat the lossy subscriber has %d of %d packets", len(lossy.Received), len(good.Received))
	w.Data.Feed.Heartbeat()
	var engine []domain.Level
	w.Exchange.View(func(c coreView) { engine = c.Book(Symbol).Depth(domain.Buy, 3) })
	rebuilt := w.Data.Depth(Symbol, domain.Buy, 3)
	say("  L2 bids in the engine:       %v", engine)
	say("  L2 bids rebuilt by publisher: %v (equal: %v)", rebuilt, slices.Equal(engine, rebuilt))
	candles := w.Data.Candles(Symbol)
	say("  %d one-minute candles retained (ring of 120); last three:", len(candles))
	for _, c := range candles[max(0, len(candles)-3):] {
		say("    open %s high %s low %s close %s volume %d", usd(c.Open), usd(c.High), usd(c.Low), usd(c.Close), c.Volume)
	}
	say("  lossy subscriber: %d packets, %d recovered by retransmission, %d lost; same stream as the good one: %v",
		len(lossy.Received), lossy.Gaps, lossy.Lost, slices.Equal(good.Received, lossy.Received))
	return nil
}
