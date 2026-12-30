package service

// Two-phase commit. Phase 1: every participant locks and votes. Phase 2: the
// coordinator tells them all the single decision. Atomic and simple, but locks
// are held across network round trips, and a participant that voted yes cannot
// decide on its own if the coordinator disappears.

import "prototypes/27-digital-wallet/internal/domain"

func (c *Coordinator) run2PC(r domain.Record) error {
	err := parallel(r.Legs, func(l domain.Leg) error { return c.router.Call(l.Account).Prepare(r.ID, l.Account, l.Delta) })
	r, crashed := c.decide(r, err)
	if crashed != nil {
		return crashed
	}
	return c.finish2PC(r)
}

func (c *Coordinator) finish2PC(r domain.Record) error {
	_ = parallel(r.Legs, func(l domain.Leg) error {
		c.router.Call(l.Account).Finish(r.ID, l.Account, r.Status == domain.Committing)
		return nil
	})
	return c.close(r)
}
