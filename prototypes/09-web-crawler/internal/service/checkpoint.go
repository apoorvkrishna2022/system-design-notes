package service

// Checkpoint and resume. A long crawl will crash. We periodically save the
// frontier, the URL-seen set and the content fingerprints; after a restart only
// the work since the last checkpoint is repeated.

import "prototypes/09-web-crawler/internal/domain"

// save must be called with c.mu held.
func (c *Crawler) save() error {
	if c.Checkpoint == nil {
		return nil
	}
	seen, err := c.Seen.Export()
	if err != nil {
		return err
	}
	sums, fps := c.Prints.All()
	return c.Checkpoint.Save(domain.Snapshot{Pending: c.Frontier.Pending(), Seen: seen,
		HostCount: c.hostCount, Prints: fps, Sums: sums})
}

// Resume loads the last checkpoint into a fresh crawler and reports how many
// URLs it still had to crawl.
func (c *Crawler) Resume() (int, error) {
	s, err := c.Checkpoint.Load()
	if err != nil {
		return 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.Seen.Import(s.Seen); err != nil {
		return 0, err
	}
	for h, n := range s.HostCount {
		c.hostCount[h] = n
	}
	for _, fp := range s.Prints {
		c.Prints.AddNear(fp)
	}
	for _, sum := range s.Sums {
		c.Prints.AddExact(sum)
	}
	for _, t := range s.Pending {
		c.Frontier.Add(t)
	}
	return len(s.Pending), nil
}
