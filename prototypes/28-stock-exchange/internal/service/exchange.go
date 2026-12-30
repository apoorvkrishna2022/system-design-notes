package service

import (
	"sync"

	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/repository"
)

// Publisher receives the outbound event stream (market data).
type Publisher interface{ Publish(domain.Event) }

// Exchange wires gateway requests through sequencer, core and the outbound
// flows. The mutex makes it one logical thread, like an application loop.
type Exchange struct {
	mu    sync.Mutex
	seq   *Sequencer
	core  *Core
	execs repository.Executions
	out   Publisher
}

// NewExchange wires the pieces and replays any commands already logged.
func NewExchange(seq *Sequencer, core *Core, execs repository.Executions, out Publisher) (*Exchange, error) {
	x := &Exchange{seq: seq, core: core, execs: execs, out: out}
	for _, c := range seq.log.From(core.Applied() + 1) {
		events, err := core.Apply(c)
		if err != nil {
			return nil, err
		}
		x.distribute(events)
	}
	return x, nil
}

// Submit sequences and executes one command.
func (x *Exchange) Submit(c domain.Command) (domain.Command, []domain.Event, error) {
	if err := c.Validate(); err != nil {
		return c, nil, err // malformed input never reaches the log
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	c, err := x.seq.Stamp(c)
	if err != nil {
		return c, nil, err
	}
	events, err := x.core.Apply(c)
	x.distribute(events)
	return c, events, err
}

func (x *Exchange) distribute(events []domain.Event) {
	for _, e := range events {
		if e.Type == domain.Traded {
			x.execs.Add(e)
		}
		x.out.Publish(e)
	}
}

// View runs fn while no command is being processed.
func (x *Exchange) View(fn func(*Core)) {
	x.mu.Lock()
	defer x.mu.Unlock()
	fn(x.core)
}

// Executions returns the reporting store.
func (x *Exchange) Executions() repository.Executions { return x.execs }
