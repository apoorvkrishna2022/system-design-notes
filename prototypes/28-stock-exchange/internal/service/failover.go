package service

// Hot-warm replication. Primary and standby both apply the same sequenced log,
// so their state is identical, but only the leader publishes. When the
// primary's heartbeats stop, the standby is promoted with a higher epoch. The
// outbound gate (a) refuses anything from an older epoch, so a primary that was
// merely slow cannot publish after being replaced ("fencing"), and (b) drops
// sequence numbers it already sent, so the new leader can safely resend.

import "prototypes/28-stock-exchange/internal/domain"

// Gate is the single exit to clients.
type Gate struct {
	Epoch   uint64
	LastSeq uint64
	Sent    []domain.Event
}

// Send forwards events from the current leader, once each.
func (g *Gate) Send(epoch uint64, events []domain.Event) (accepted bool) {
	if epoch < g.Epoch {
		return false
	}
	g.Epoch = epoch
	for _, e := range events {
		if e.Seq > g.LastSeq {
			g.Sent, g.LastSeq = append(g.Sent, e), e.Seq
		}
	}
	return true
}

// Replica is one engine instance following the command log.
type Replica struct {
	Name   string
	Core   *Core
	Epoch  uint64
	Leader bool
	outbox []domain.Event // produced but not yet known to be published
}

// Consume applies commands; only the leader publishes the results.
func (r *Replica) Consume(cmds []domain.Command, gate *Gate) error {
	for _, c := range cmds {
		events, err := r.Core.Apply(c)
		if err != nil {
			return err
		}
		if r.Leader {
			gate.Send(r.Epoch, events)
		} else {
			// Keep recent output in case the leader died before sending it.
			r.outbox = append(r.outbox, events...)
			if len(r.outbox) > 1024 {
				r.outbox = r.outbox[len(r.outbox)-1024:]
			}
		}
	}
	return nil
}

// Promote makes a standby the leader and resends what may have been lost.
func (r *Replica) Promote(epoch uint64, gate *Gate) {
	r.Leader, r.Epoch = true, epoch
	gate.Send(epoch, r.outbox)
	r.outbox = nil
}

// Monitor declares the leader dead after MaxMissed heartbeat intervals.
type Monitor struct {
	MaxMissed, missed int
}

// Tick records one interval and reports whether to fail over.
func (m *Monitor) Tick(heartbeat bool) bool {
	if heartbeat {
		m.missed = 0
		return false
	}
	m.missed++
	return m.missed == m.MaxMissed
}
