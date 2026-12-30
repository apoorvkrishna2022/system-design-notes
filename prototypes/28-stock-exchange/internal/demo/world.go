// Package demo holds the narrated scenarios and the wiring they share.
package demo

import (
	"math/rand/v2"
	"time"

	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/marketdata"
	"prototypes/28-stock-exchange/internal/repository"
	"prototypes/28-stock-exchange/internal/service"
)

// Symbol is the stock traded in the demo (made up).
const Symbol = "ACME"

var users = []string{"ana", "ben", "cho", "dev", "eli"}

// NewCore builds a funded core. Every replica must start from this same state.
func NewCore(newBook func() repository.Book) *service.Core {
	c := service.NewCore(repository.NewMemoryAccounts(), newBook)
	for _, u := range users {
		c.Fund(u, 1_000_000_000_00, Symbol, 10_000_000)
	}
	c.DailyLimit = 100_000_000
	return c
}

// World is one wired exchange.
type World struct {
	Exchange *service.Exchange
	Data     *marketdata.Publisher
}

// NewWorld wires log -> sequencer -> core -> market data.
func NewWorld(log repository.CommandLog, clock func() int64) (*World, error) {
	md := marketdata.NewPublisher(time.Minute)
	x, err := service.NewExchange(service.NewSequencer(log, clock), NewCore(repository.NewLinkedBook),
		&repository.MemoryExecutions{}, md)
	return &World{x, md}, err
}

// Workload makes n reproducible commands around a price of $100: mostly new
// orders, some cancels of earlier ones.
func Workload(n int, seed uint64) []domain.Command {
	rng := rand.New(rand.NewPCG(seed, seed))
	out := make([]domain.Command, n)
	for i := range out {
		c := domain.Command{Seq: uint64(i + 1), Time: int64(i) * int64(time.Millisecond), Type: domain.NewOrder,
			User: users[rng.IntN(len(users))], Symbol: Symbol, Side: domain.Side(1 + rng.IntN(2)),
			Price: 100_00 + rng.Int64N(41) - 20, Qty: 1 + rng.Int64N(100)}
		if i > 10 && rng.IntN(10) < 3 {
			target := out[i-1-rng.IntN(10)]
			c = domain.Command{Seq: c.Seq, Time: c.Time, Type: domain.CancelOrder, User: target.User,
				Symbol: Symbol, OrderID: target.Seq}
		}
		out[i] = c
	}
	return out
}

// Replay feeds commands to a core, renumbering them in the order given.
func Replay(core *service.Core, cmds []domain.Command) error {
	for i, c := range cmds {
		c.Seq = uint64(i + 1)
		if _, err := core.Apply(c); err != nil {
			return err
		}
	}
	return nil
}
