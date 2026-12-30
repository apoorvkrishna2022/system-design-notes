// Package service is the exchange's business logic. It depends on repository
// interfaces injected through constructors.
//
// core.go is the deterministic heart: order manager (risk, funds) and matching
// engine, run by ONE goroutine on sequenced commands. No locks, no clock, no
// randomness, no I/O. Same commands in the same order give the same result on
// every machine, which is what replay and failover rely on.
package service

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/repository"
)

// Core holds the books and applies commands to them.
type Core struct {
	books      map[string]repository.Book
	newBook    func() repository.Book
	accounts   repository.Accounts
	DailyLimit int64 // max shares a user may order per symbol per day
	applied    uint64
	outSeq     uint64
}

// NewCore creates a core; newBook picks the order book implementation.
func NewCore(accounts repository.Accounts, newBook func() repository.Book) *Core {
	return &Core{books: map[string]repository.Book{}, newBook: newBook, accounts: accounts, DailyLimit: 1_000_000}
}

// Fund seeds a wallet. It happens before trading opens, so every replica must be
// funded the same way before it replays.
func (c *Core) Fund(user string, cash int64, symbol string, shares int64) {
	a := c.accounts.Get(user)
	a.Cash += cash
	a.Shares[symbol] += shares
}

// Applied is the sequence number of the last command processed.
func (c *Core) Applied() uint64 { return c.applied }

// Book returns the book of a symbol (creating it).
func (c *Core) Book(symbol string) repository.Book {
	b, ok := c.books[symbol]
	if !ok {
		b = c.newBook()
		c.books[symbol] = b
	}
	return b
}

// Account returns a wallet.
func (c *Core) Account(user string) repository.Account { return *c.accounts.Get(user) }

// Apply processes the next command and returns what happened. A gap in the
// sequence is refused: applying out of order would silently diverge.
func (c *Core) Apply(cmd domain.Command) ([]domain.Event, error) {
	if cmd.Seq != c.applied+1 {
		return nil, fmt.Errorf("%w: got %d, want %d", domain.ErrSequence, cmd.Seq, c.applied+1)
	}
	c.applied = cmd.Seq
	var out []domain.Event
	emit := func(e domain.Event) {
		c.outSeq++
		e.Seq, e.Command, e.Time, e.Symbol = c.outSeq, cmd.Seq, cmd.Time, cmd.Symbol
		out = append(out, e)
	}
	var err error
	switch {
	case cmd.Validate() != nil:
		err = cmd.Validate()
	case cmd.Type == domain.CancelOrder:
		err = c.cancel(cmd, emit)
	default:
		err = c.place(cmd, emit)
	}
	if err != nil {
		emit(domain.Event{Type: domain.Rejected, OrderID: cmd.Seq, User: cmd.User, Side: cmd.Side,
			Price: cmd.Price, Qty: cmd.Qty, Reason: err.Error()})
	}
	return out, nil
}

// reserve runs the risk check and withholds funds before an order may trade.
func (c *Core) reserve(cmd domain.Command) error {
	a := c.accounts.Get(cmd.User)
	// The trading day comes from the sequencer's timestamp, not from a clock.
	if day := cmd.Time / int64(24*time.Hour); day != a.Day {
		a.Day = day
		clear(a.Volume)
	}
	if a.Volume[cmd.Symbol]+cmd.Qty > c.DailyLimit {
		return domain.ErrRisk
	}
	if cmd.Side == domain.Buy {
		need := cmd.Price * cmd.Qty
		if a.Cash-a.HeldCash < need {
			return domain.ErrFunds
		}
		a.HeldCash += need
	} else {
		if a.Shares[cmd.Symbol]-a.HeldShares[cmd.Symbol] < cmd.Qty {
			return domain.ErrFunds
		}
		a.HeldShares[cmd.Symbol] += cmd.Qty
	}
	a.Volume[cmd.Symbol] += cmd.Qty
	return nil
}

// place matches the incoming order against the opposite side, best price and
// oldest first, then rests whatever is left.
func (c *Core) place(cmd domain.Command, emit func(domain.Event)) error {
	if err := c.reserve(cmd); err != nil {
		return err
	}
	book := c.Book(cmd.Symbol)
	left := cmd.Qty
	for left > 0 {
		maker, ok := book.Best(cmd.Side.Opposite())
		crosses := ok && ((cmd.Side == domain.Buy && maker.Price <= cmd.Price) ||
			(cmd.Side == domain.Sell && maker.Price >= cmd.Price))
		if !crosses {
			break
		}
		qty := min(left, maker.Qty)
		left -= qty
		book.Reduce(maker.ID, qty)
		buyer, seller, buyLimit := cmd.User, maker.User, cmd.Price
		if cmd.Side == domain.Sell {
			buyer, seller, buyLimit = maker.User, cmd.User, maker.Price
		}
		c.settle(buyer, seller, cmd.Symbol, qty, maker.Price, buyLimit)
		// The trade happens at the resting order's price.
		emit(domain.Event{Type: domain.Traded, OrderID: cmd.Seq, User: cmd.User, Maker: maker.ID,
			MUser: maker.User, Side: cmd.Side, Price: maker.Price, Qty: qty})
	}
	if left > 0 {
		book.Add(domain.Order{ID: cmd.Seq, User: cmd.User, Symbol: cmd.Symbol, Side: cmd.Side, Price: cmd.Price, Qty: left,
			Day: c.accounts.Get(cmd.User).Day})
		emit(domain.Event{Type: domain.Accepted, OrderID: cmd.Seq, User: cmd.User, Side: cmd.Side, Price: cmd.Price, Qty: left})
	}
	return nil
}

// settle moves money and shares. The buyer had reserved at their limit price, so
// releasing that and paying the trade price returns any price improvement.
func (c *Core) settle(buyer, seller, symbol string, qty, price, buyLimit int64) {
	b, s := c.accounts.Get(buyer), c.accounts.Get(seller)
	b.HeldCash -= buyLimit * qty
	b.Cash -= price * qty
	b.Shares[symbol] += qty
	s.HeldShares[symbol] -= qty
	s.Shares[symbol] -= qty
	s.Cash += price * qty
}

func (c *Core) cancel(cmd domain.Command, emit func(domain.Event)) error {
	book := c.Book(cmd.Symbol)
	o, ok := book.Get(cmd.OrderID)
	if !ok || o.User != cmd.User {
		return domain.ErrNotFound
	}
	book.Reduce(o.ID, o.Qty)
	a := c.accounts.Get(o.User)
	if o.Side == domain.Buy {
		a.HeldCash -= o.Price * o.Qty
	} else {
		a.HeldShares[o.Symbol] -= o.Qty
	}
	if o.Day == cmd.Time/int64(24*time.Hour) && o.Day == a.Day {
		a.Volume[o.Symbol] -= o.Qty // only today's limit gets today's cancel back
	}
	emit(domain.Event{Type: domain.Cancelled, OrderID: o.ID, User: o.User, Side: o.Side, Price: o.Price, Qty: o.Qty})
	return nil
}

// Hash fingerprints books and wallets so that replicas can be compared.
func (c *Core) Hash() uint64 {
	h := uint64(14695981039346656037) // FNV-1a over a canonical text form
	add := func(format string, a ...any) {
		for _, b := range []byte(fmt.Sprintf(format, a...)) {
			h = (h ^ uint64(b)) * 1099511628211
		}
	}
	for _, sym := range slices.Sorted(maps.Keys(c.books)) {
		for _, side := range []domain.Side{domain.Buy, domain.Sell} {
			for _, o := range c.books[sym].Orders(side) {
				add("%s %d %d %d;", sym, o.ID, o.Price, o.Qty)
			}
		}
	}
	for _, u := range c.accounts.Users() {
		a := c.accounts.Get(u)
		if a.Cash == 0 && a.HeldCash == 0 && len(a.Shares)+len(a.HeldShares) == 0 {
			continue // merely looking a user up creates an empty wallet
		}
		add("%s %d %d %v %v;", u, a.Cash, a.HeldCash, a.Shares, a.HeldShares)
	}
	return h
}
