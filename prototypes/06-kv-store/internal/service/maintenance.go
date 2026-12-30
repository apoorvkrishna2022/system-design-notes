package service

import "errors"

// Background work every node does: gossip, delivering what is in flight and
// hinted handoff.

const (
	gossipFanout = 2
	failAfter    = 8 // gossip rounds without a fresh heartbeat
)

func (c *Cluster) suspects(observer *node, target string) bool {
	return observer.view.Suspects(target, c.round, failAfter)
}

func (c *Cluster) suspectsOf(n *node) []string {
	out := []string{}
	for _, id := range c.ids {
		if id != n.id && c.suspects(n, id) {
			out = append(out, id)
		}
	}
	return out
}

// Suspects lists the nodes observer believes are down.
func (c *Cluster) Suspects(observer string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.nodes[observer]; n != nil {
		return c.suspectsOf(n)
	}
	return nil
}

// Settle delivers in-flight replica writes. Messages to a node that is now
// unreachable are lost, and have to be fixed by repair.
func (c *Cluster) Settle() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.settle()
}

func (c *Cluster) settle() error {
	var errs []error
	for _, d := range c.pending {
		if c.net.Reachable(d.from, d.to) {
			errs = append(errs, c.apply(d.to, d.hintFor, d.key, d.versions))
		}
	}
	c.pending = nil
	return errors.Join(errs...)
}

// Tick runs one round of background work. A server does this on a timer.
func (c *Cluster) Tick() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	err := c.settle()
	c.round++
	for _, id := range c.ids {
		n := c.nodes[id]
		if n.repo == nil {
			continue
		}
		n.view.Beat(id, n.generation, c.round)
		// Random peers, sometimes including suspected ones, so that a healed
		// node is noticed.
		for _, i := range c.net.Perm(len(c.ids))[:min(gossipFanout+1, len(c.ids))] {
			if peer := c.ids[i]; peer != id && c.net.Reachable(id, peer) {
				n.view.SendTo(c.nodes[peer].view, c.round)
			}
		}
	}
	return errors.Join(err, c.handoff())
}

// handoff returns hinted data to its owner once the owner is reachable again.
func (c *Cluster) handoff() error {
	var errs []error
	for _, id := range c.ids {
		holder := c.nodes[id]
		if holder.repo == nil {
			continue
		}
		hints, err := holder.repo.Hints()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, h := range hints {
			if !c.net.Reachable(id, h.Target) {
				continue
			}
			// Delete the hint only after the owner has it.
			if err := c.nodes[h.Target].repo.Merge(h.Key, h.Versions); err != nil {
				errs = append(errs, err)
				continue
			}
			errs = append(errs, holder.repo.DeleteHint(h.Target, h.Key))
		}
	}
	return errors.Join(errs...)
}
