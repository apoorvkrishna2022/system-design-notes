// Package service is the aggregation pipeline as a MapReduce-style graph:
//
//	map (validate, route by ad) -> aggregate (count per window) -> reduce (top N)
//
// It depends on repository interfaces only.
package service

import (
	"prototypes/21-ad-click-aggregation/internal/domain"
	"prototypes/21-ad-click-aggregation/internal/hashing"
	"prototypes/21-ad-click-aggregation/internal/repository"
)

// Mapper is the map node: clean the input, keep the raw copy, and send each
// click to the partition that owns its ad.
type Mapper struct {
	Log repository.EventLog
	Raw repository.RawStore
	// HotAds spreads one very popular ad over several partitions.
	HotAds map[string]int

	Invalid int
}

// Route picks the partition. A hot ad is split by hashing the CLICK id, not
// round robin, so that a resent click reaches the same node and is recognised.
func (m *Mapper) Route(c domain.Click) int {
	n := m.Log.Partitions()
	p := hashing.Partition(c.AdID, n)
	if split := m.HotAds[c.AdID]; split > 1 {
		p = (p + hashing.Partition(c.ID, split)) % n
	}
	return p
}

// maxClockSkew is how far a client's clock may run ahead of ours. The watermark
// follows the newest event time, so one click stamped far in the future would
// make every later click look too late.
const maxClockSkew = domain.Minute

// Ingest handles one incoming click.
func (m *Mapper) Ingest(c domain.Click) error {
	if c.ID == "" || c.AdID == "" || c.EventTime <= 0 ||
		(c.IngestTime > 0 && c.EventTime > c.IngestTime+maxClockSkew) {
		m.Invalid++
		return nil
	}
	if c.Country == "" {
		c.Country = "unknown"
	}
	if err := m.Raw.Append(c); err != nil {
		return err
	}
	m.Log.Append(m.Route(c), c)
	return nil
}
