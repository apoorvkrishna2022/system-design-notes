package repository

import (
	"fmt"
	"slices"
	"sync"

	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/gorilla"
	"prototypes/20-metrics-monitoring/internal/invindex"
)

const (
	samplesPerChunk = 120

	// Retention tiers from the chapter.
	rawRetention    = 7 * domain.Day
	minuteRetention = 30 * domain.Day
	hourRetention   = 365 * domain.Day
)

type series struct {
	labels  domain.Labels
	chunks  []*gorilla.Chunk // raw data; the last one is the open "head"
	minutes []domain.Point   // 1-minute rollups
	hours   []domain.Point   // 1-hour rollups
}

// CompressedStore is the in-memory time-series database.
type CompressedStore struct {
	mu        sync.RWMutex
	series    map[string]int // canonical labels -> id
	byID      []*series
	index     *invindex.Index
	perMetric map[string]int
	maxSeries int // cardinality limit per metric name
	rejected  int
}

func NewCompressedStore(maxSeriesPerMetric int) *CompressedStore {
	return &CompressedStore{series: map[string]int{}, index: invindex.New(),
		perMetric: map[string]int{}, maxSeries: maxSeriesPerMetric}
}

// Append adds a sample. Each series only moves forward in time.
func (c *CompressedStore) Append(l domain.Labels, s domain.Sample) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, _, err := c.append(l, s)
	return err
}

// append returns the series id and whether the series is new.
func (c *CompressedStore) append(l domain.Labels, s domain.Sample) (id int, created bool, err error) {
	key := l.String()
	id, ok := c.series[key]
	if !ok {
		// Every new label combination costs index entries and a chunk, so an
		// unbounded label (user id, request id) can sink the database.
		if c.perMetric[l[domain.NameLabel]] >= c.maxSeries {
			c.rejected++
			return 0, false, fmt.Errorf("%w: %s", domain.ErrCardinality, l[domain.NameLabel])
		}
		id = len(c.byID)
		sr := &series{labels: l.Clone()}
		c.series[key] = id
		c.byID = append(c.byID, sr)
		c.index.Add(id, sr.labels)
		c.perMetric[l[domain.NameLabel]]++
	}
	sr := c.byID[id]
	n := len(sr.chunks)
	if n > 0 && s.T <= sr.chunks[n-1].MaxT() {
		return id, false, domain.ErrOld
	}
	if n == 0 || sr.chunks[n-1].Count() >= samplesPerChunk {
		sr.chunks = append(sr.chunks, &gorilla.Chunk{}) // seal the old one
		n++
	}
	sr.chunks[n-1].Append(s.T, s.V)
	return id, !ok, nil
}

// Select uses the index to find series, then reads every tier.
func (c *CompressedStore) Select(ms []domain.Matcher, from, to int64) ([]domain.SeriesData, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var out []domain.SeriesData
	for _, id := range c.index.Lookup(ms) {
		sr := c.byID[id]
		d := domain.SeriesData{Labels: sr.labels}
		add := func(p domain.Point) {
			if p.T > from && p.T <= to {
				d.Points = append(d.Points, p)
			}
		}
		for _, p := range sr.hours {
			add(p)
		}
		for _, p := range sr.minutes {
			add(p)
		}
		for _, ch := range sr.chunks {
			if ch.MaxT() <= from || ch.MinT() > to {
				continue // skip without decompressing
			}
			samples, err := ch.Samples()
			if err != nil {
				return nil, err
			}
			for _, s := range samples {
				add(domain.PointOf(s))
			}
		}
		if len(d.Points) > 0 {
			out = append(out, d)
		}
	}
	return out, nil
}

// rollup adds p to the bucket of the given width. Input arrives oldest first.
func rollup(dst []domain.Point, p domain.Point, width int64) []domain.Point {
	p.T -= p.T % width
	if n := len(dst); n > 0 && dst[n-1].T == p.T {
		dst[n-1].Merge(p)
		return dst
	}
	return append(dst, p)
}

// Compact downsamples raw -> 1m -> 1h and expires data. Production systems run
// it in the background over immutable blocks.
func (c *CompressedStore) Compact(now int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, sr := range c.byID {
		// Raw -> 1 minute, a whole chunk at a time (never the open one).
		for len(sr.chunks) > 1 && sr.chunks[0].MaxT() < now-rawRetention {
			samples, err := sr.chunks[0].Samples()
			if err != nil {
				return err
			}
			for _, s := range samples {
				sr.minutes = rollup(sr.minutes, domain.PointOf(s), domain.Minute)
			}
			sr.chunks = sr.chunks[1:]
		}
		n := 0
		for n < len(sr.minutes) && sr.minutes[n].T < now-minuteRetention {
			sr.hours = rollup(sr.hours, sr.minutes[n], domain.Hour)
			n++
		}
		sr.minutes = slices.Clone(sr.minutes[n:])
		sr.hours = slices.DeleteFunc(sr.hours, func(p domain.Point) bool { return p.T < now-hourRetention })
	}
	return nil
}

func (c *CompressedStore) Stats() (st domain.Stats) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, sr := range c.byID {
		st.Series++
		st.Minutes += len(sr.minutes)
		st.Hours += len(sr.hours)
		for _, ch := range sr.chunks {
			st.Raw += ch.Count()
			st.RawBytes += ch.Bytes()
		}
	}
	st.Rejected = c.rejected
	return st
}
