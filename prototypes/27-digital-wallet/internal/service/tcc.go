package service

// Try-Confirm/Cancel: two independent local transactions per participant. No
// lock outlives a single call, so hot accounts are not blocked, but between Try
// and Confirm the money is in flight: it has left the sender and not yet
// arrived. The coordinator must always finish one way or the other.

import "prototypes/27-digital-wallet/internal/domain"

func (c *Coordinator) runTCC(r domain.Record) error {
	err := parallel(r.Legs, func(l domain.Leg) error { return c.router.Call(l.Account).Try(r.ID, l.Account, l.Delta) })
	r, crashed := c.decide(r, err)
	if crashed != nil {
		return crashed
	}
	return c.finishTCC(r)
}

func (c *Coordinator) finishTCC(r domain.Record) error {
	_ = parallel(r.Legs, func(l domain.Leg) error {
		if r.Status == domain.Committing {
			c.router.Call(l.Account).Confirm(r.ID, l.Account)
		} else {
			c.router.Call(l.Account).Cancel(r.ID, l.Account, l.Delta)
		}
		return nil
	})
	return c.close(r)
}
