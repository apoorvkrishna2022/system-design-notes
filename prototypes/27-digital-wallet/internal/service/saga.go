package service

// Saga (orchestrated): a chain of ordinary local transactions executed one by
// one, debits first. When a step fails, the earlier ones are undone by
// compensating transactions in reverse order. Latency grows with the number of
// steps because they do not run in parallel.

import "prototypes/27-digital-wallet/internal/domain"

func (c *Coordinator) runSaga(r domain.Record) error {
	for r.Status == domain.Pending && r.Done < len(r.Legs) {
		l := r.Legs[r.Done]
		if err := c.router.Call(l.Account).Apply(r.ID, l.Account, l.Delta); err != nil {
			r.Status, r.Reason = domain.Aborting, l.Account+": "+err.Error()
			c.log.Save(r)
			break
		}
		if c.CrashAt == AfterPhase1 { // step done but progress not yet logged
			return ErrCrash
		}
		r.Done++
		c.log.Save(r)
	}
	if r.Status == domain.Pending {
		r.Status = domain.Committing
		return c.close(r)
	}
	if c.CrashAt == AfterDecision {
		return ErrCrash
	}
	for i := r.Done - 1; i >= 0; i-- {
		c.router.Call(r.Legs[i].Account).Compensate(r.ID, r.Legs[i].Account)
	}
	return c.close(r)
}
