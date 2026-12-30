package service_test

import (
	"errors"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"testing"

	"prototypes/28-stock-exchange/internal/demo"
	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/repository"
	"prototypes/28-stock-exchange/internal/service"
)

// Money and shares are conserved, the book never crosses, and the naive book
// behaves exactly like the efficient one.
func TestInvariantsAndBothBooksAgree(t *testing.T) {
	a := demo.NewCore(repository.NewLinkedBook)
	b := demo.NewCore(repository.NewSliceBook)
	users := []string{"ana", "ben", "cho", "dev", "eli"}
	totals := func() (cash, shares int64) {
		for _, u := range users {
			acc := a.Account(u)
			cash, shares = cash+acc.Cash, shares+acc.Shares[demo.Symbol]
			if acc.HeldCash < 0 || acc.HeldShares[demo.Symbol] < 0 || acc.HeldCash > acc.Cash {
				t.Fatal("bad holds", u, acc)
			}
		}
		return
	}
	cash, shares := totals()
	for i, c := range demo.Workload(5000, 42) {
		ea, err := a.Apply(c)
		if err != nil {
			t.Fatal(err)
		}
		eb, _ := b.Apply(c)
		if !slices.Equal(ea, eb) {
			t.Fatal("books disagree at", i, ea, eb)
		}
		bid, ok1 := a.Book(demo.Symbol).Best(domain.Buy)
		ask, ok2 := a.Book(demo.Symbol).Best(domain.Sell)
		if ok1 && ok2 && bid.Price >= ask.Price {
			t.Fatal("crossed book at", i)
		}
		// Held amounts are exactly what the resting orders could still take.
		held := map[string][2]int64{}
		for _, side := range []domain.Side{domain.Buy, domain.Sell} {
			for _, o := range a.Book(demo.Symbol).Orders(side) {
				h := held[o.User]
				if side == domain.Buy {
					h[0] += o.Price * o.Qty
				} else {
					h[1] += o.Qty
				}
				held[o.User] = h
			}
		}
		for _, u := range users {
			acc := a.Account(u)
			if got := [2]int64{acc.HeldCash, acc.HeldShares[demo.Symbol]}; got != held[u] {
				t.Fatal("holds do not match open orders at", i, u, got, held[u])
			}
		}
		if i%500 == 0 {
			if c2, s2 := totals(); c2 != cash || s2 != shares {
				t.Fatal("money or shares created", i)
			}
		}
	}
	if a.Hash() != b.Hash() {
		t.Fatal("state differs")
	}
}

func TestPriceTimePriorityAndImprovement(t *testing.T) {
	c := demo.NewCore(repository.NewLinkedBook)
	var seq uint64
	apply := func(user string, side domain.Side, qty, price int64) []domain.Event {
		seq++
		ev, err := c.Apply(domain.Command{Seq: seq, Type: domain.NewOrder, User: user, Symbol: demo.Symbol, Side: side, Qty: qty, Price: price})
		if err != nil {
			t.Fatal(err)
		}
		return ev
	}
	apply("ana", domain.Sell, 5, 102)
	apply("ben", domain.Sell, 5, 101)
	apply("cho", domain.Sell, 5, 101)
	before := c.Account("dev")
	ev := apply("dev", domain.Buy, 12, 105)
	var makers []string
	for _, e := range ev {
		makers = append(makers, e.MUser)
	}
	if !slices.Equal(makers, []string{"ben", "cho", "ana"}) {
		t.Fatal(makers)
	}
	after := c.Account("dev")
	if before.Cash-after.Cash != 10*101+2*102 || after.HeldCash != 0 {
		t.Fatal("buyer should pay maker prices", before.Cash-after.Cash, after.HeldCash)
	}
}

func TestRiskFundsAndCancel(t *testing.T) {
	c := service.NewCore(repository.NewMemoryAccounts(), repository.NewLinkedBook)
	c.Fund("u", 1000, "ACME", 10)
	c.DailyLimit = 20
	var seq uint64
	apply := func(cmd domain.Command) domain.Event {
		seq++
		cmd.Seq, cmd.Symbol = seq, "ACME"
		if cmd.User == "" {
			cmd.User = "u"
		}
		ev, err := c.Apply(cmd)
		if err != nil {
			t.Fatal(err)
		}
		return ev[0]
	}
	buy := domain.Command{Type: domain.NewOrder, Side: domain.Buy, Qty: 8, Price: 100}
	first := apply(buy)
	if first.Type != domain.Accepted || apply(buy).Reason != domain.ErrFunds.Error() {
		t.Fatal("held cash must not be spendable")
	}
	if apply(domain.Command{Type: domain.NewOrder, Side: domain.Sell, Qty: 13, Price: 100}).Reason != domain.ErrRisk.Error() {
		t.Fatal("limit")
	}
	if apply(domain.Command{User: "thief", Type: domain.CancelOrder, OrderID: first.OrderID}).Type != domain.Rejected {
		t.Fatal("cancelled someone else's order")
	}
	if apply(domain.Command{Type: domain.CancelOrder, OrderID: first.OrderID}).Type != domain.Cancelled {
		t.Fatal("cancel")
	}
	if apply(buy).Type != domain.Accepted {
		t.Fatal("cancel must release funds")
	}
}

func TestReplayIsDeterministicAndGapRefused(t *testing.T) {
	cmds := demo.Workload(3000, 7)
	a, b, c := demo.NewCore(repository.NewLinkedBook), demo.NewCore(repository.NewLinkedBook), demo.NewCore(repository.NewLinkedBook)
	shuffled := slices.Clone(cmds)
	rand.New(rand.NewPCG(1, 1)).Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	for _, err := range []error{demo.Replay(a, cmds), demo.Replay(b, cmds), demo.Replay(c, shuffled)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if a.Hash() != b.Hash() || a.Hash() == c.Hash() {
		t.Fatal("determinism")
	}
	if _, err := a.Apply(domain.Command{Seq: 1}); !errors.Is(err, domain.ErrSequence) {
		t.Fatal(err)
	}
}

func TestExchangeRecoversFromMmapLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	open := func() (*demo.World, *repository.MmapLog) {
		log, err := repository.OpenMmapLog(path, 1000)
		if err != nil {
			t.Fatal(err)
		}
		var now int64
		w, err := demo.NewWorld(log, func() int64 { now++; return now })
		if err != nil {
			t.Fatal(err)
		}
		return w, log
	}
	hash := func(w *demo.World) (h uint64) {
		w.Exchange.View(func(c *service.Core) { h = c.Hash() })
		return
	}
	w, log := open()
	for _, c := range demo.Workload(500, 2) {
		if _, _, err := w.Exchange.Submit(c); err != nil {
			t.Fatal(err)
		}
	}
	want := hash(w)
	_ = log.Close()
	w, log = open()
	defer log.Close()
	if hash(w) != want {
		t.Fatal("recovery differs")
	}
	got, _, err := w.Exchange.Submit(demo.Workload(1, 1)[0])
	if err != nil || got.Seq != 501 {
		t.Fatal(got.Seq, err)
	}
}

func TestFailoverPublishesEachEventOnce(t *testing.T) {
	cmds := demo.Workload(400, 11)
	gate, ref := &service.Gate{}, &service.Gate{}
	single := &service.Replica{Core: demo.NewCore(repository.NewLinkedBook), Leader: true}
	warm := &service.Replica{Core: demo.NewCore(repository.NewLinkedBook)}
	primary := &service.Replica{Core: demo.NewCore(repository.NewLinkedBook), Leader: true, Epoch: 1}
	for _, err := range []error{single.Consume(cmds, ref), primary.Consume(cmds[:200], gate), warm.Consume(cmds[:250], gate)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	warm.Promote(2, gate)
	if err := warm.Consume(cmds[250:], gate); err != nil {
		t.Fatal(err)
	}
	if gate.Send(1, []domain.Event{{Seq: 1 << 40}}) || !slices.Equal(gate.Sent, ref.Sent) {
		t.Fatal("fencing or exactly-once broken", len(gate.Sent), len(ref.Sent))
	}
}
