package service

import (
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"

	"prototypes/21-ad-click-aggregation/internal/domain"
	"prototypes/21-ad-click-aggregation/internal/repository"
	"prototypes/21-ad-click-aggregation/internal/window"
)

// Config holds the accuracy/latency knobs.
type Config struct {
	WatermarkDelay  int64 // wait this long for stragglers before emitting
	AllowedLateness int64 // after emitting, still accept corrections this long
}

// Stats counts what happened to the input.
type Stats struct {
	Processed, Duplicates, Corrections, Dropped int
	Windows                                     int
	EmitDelay                                   int64 // total event time between window end and emission
}

// state is everything the node holds in memory, and therefore everything a
// snapshot must contain.
type state struct {
	MaxSeen int64
	Open    map[string]int64 // windows still collecting
	Seen    map[string]int64 // click id -> window end, for deduplication
	Stats   Stats
}

// Aggregator is one aggregate node: it owns one input partition. It is not
// safe for concurrent use; run one goroutine per partition.
type Aggregator struct {
	partition int
	log       repository.EventLog
	store     repository.AggregateStore
	cfg       Config
	offset    int
	st        state
	pending   []domain.Row // emitted but not yet committed
	nextEnd   int64        // earliest end among the open windows
}

// NewAggregator resumes from the last checkpoint, which is all a replacement
// node needs after a crash.
func NewAggregator(partition int, log repository.EventLog, store repository.AggregateStore, cfg Config) (*Aggregator, error) {
	a := &Aggregator{partition: partition, log: log, store: store, cfg: cfg,
		nextEnd: math.MaxInt64, st: state{Open: map[string]int64{}, Seen: map[string]int64{}}}
	offset, saved := store.Restore(partition)
	a.offset = offset
	if len(saved) > 0 {
		if err := json.Unmarshal(saved, &a.st); err != nil {
			return nil, err
		}
		for key := range a.st.Open {
			a.nextEnd = min(a.nextEnd, decodeKey(key).Minute+domain.Minute)
		}
	}
	return a, nil
}

// Stats returns counters as of the last processed event.
func (a *Aggregator) Stats() Stats { return a.st.Stats }

func encodeKey(k domain.Key) string {
	return strconv.FormatInt(k.Minute, 10) + "|" + k.Filter + "|" + k.AdID
}

func decodeKey(s string) domain.Key {
	parts := strings.SplitN(s, "|", 3)
	minute, _ := strconv.ParseInt(parts[0], 10, 64)
	return domain.Key{Minute: minute, Filter: parts[1], AdID: parts[2]}
}

func (a *Aggregator) watermark() int64 {
	return window.Watermark{Delay: a.cfg.WatermarkDelay, MaxSeen: a.st.MaxSeen}.Current()
}

func (a *Aggregator) process(c domain.Click) {
	a.st.Stats.Processed++
	start := window.Tumbling(c.EventTime, domain.Minute)
	end, wm := start+domain.Minute, a.watermark()
	switch _, dup := a.st.Seen[c.ID]; {
	case dup:
		a.st.Stats.Duplicates++
		return
	case end <= wm && wm-end >= a.cfg.AllowedLateness:
		a.st.Stats.Dropped++ // too late: left for reconciliation
		return
	}
	a.st.Seen[c.ID] = end
	for _, f := range domain.Filters {
		if !f.Match(c) {
			continue
		}
		k := domain.Key{Minute: start, AdID: c.AdID, Filter: f.ID}
		if end <= wm {
			// The window was already published: publish a correction.
			a.pending = append(a.pending, domain.Row{Key: k, Delta: 1})
		} else {
			a.st.Open[encodeKey(k)]++
			a.nextEnd = min(a.nextEnd, end)
		}
	}
	if end <= wm {
		a.st.Stats.Corrections++
	}
	a.st.MaxSeen = max(a.st.MaxSeen, c.EventTime)
	// Emit as soon as the watermark passes a window, not at the batch end.
	if wm := a.watermark(); wm >= a.nextEnd {
		a.closeWindows(wm)
	}
}

// closeWindows emits every window that ends at or before the watermark.
func (a *Aggregator) closeWindows(wm int64) {
	ended := map[int64]bool{}
	a.nextEnd = math.MaxInt64
	for key, n := range a.st.Open {
		k := decodeKey(key)
		if end := k.Minute + domain.Minute; end <= wm {
			a.pending = append(a.pending, domain.Row{Key: k, Delta: n})
			delete(a.st.Open, key)
			ended[end] = true
		} else {
			a.nextEnd = min(a.nextEnd, end)
		}
	}
	for end := range ended {
		if wm != math.MaxInt64 { // windows forced out at end of stream have no delay
			a.st.Stats.Windows++
			a.st.Stats.EmitDelay += a.st.MaxSeen - end
		}
	}
}

func (a *Aggregator) commit() error {
	// An id can be forgotten once a copy of it would be dropped anyway.
	wm := a.watermark()
	for id, end := range a.st.Seen {
		if end <= wm && wm-end >= a.cfg.AllowedLateness {
			delete(a.st.Seen, id)
		}
	}
	b, err := json.Marshal(a.st)
	if err != nil {
		return err
	}
	slices.SortFunc(a.pending, func(x, y domain.Row) int { return cmp.Compare(encodeKey(x.Key), encodeKey(y.Key)) })
	err = a.store.Commit(domain.Checkpoint{Partition: a.partition, Offset: a.offset, Rows: a.pending, State: b})
	a.pending = nil
	return err
}

// Step processes one micro-batch and commits it. After an error the node must
// be thrown away, like a crashed process.
func (a *Aggregator) Step(batch int) (n int, err error) {
	events := a.log.Read(a.partition, a.offset, batch)
	if len(events) == 0 {
		return 0, nil
	}
	for _, c := range events {
		a.process(c)
	}
	a.offset += len(events)
	return len(events), a.commit()
}

// Idle moves the clock of a partition that has no input. Without it a quiet
// partition would hold its last windows open forever.
func (a *Aggregator) Idle(now int64) error {
	a.st.MaxSeen = max(a.st.MaxSeen, now)
	if a.watermark() < a.nextEnd {
		return nil
	}
	a.closeWindows(a.watermark())
	return a.commit()
}

// Flush closes all windows: the stream has ended.
func (a *Aggregator) Flush() error {
	a.closeWindows(math.MaxInt64)
	return a.commit()
}
