// Package window implements the four window types of the chapter. Each
// answers one question: which window(s) does an event at time t belong to?
package window

import "slices"

// Tumbling: fixed, back to back, no overlap. Every event is in exactly one.
func Tumbling(t, size int64) int64 { return t - mod(t, size) }

// Hopping: fixed size, a new one starts every hop, so they overlap and an
// event is in size/hop of them.
func Hopping(t, size, hop int64) (starts []int64) {
	for s := t - mod(t, hop); s > t-size; s -= hop {
		starts = append(starts, s)
	}
	slices.Reverse(starts)
	return starts
}

// Sliding: the span of length size that ends at each point in time. In
// practice it is built by summing small tumbling buckets, which is what this
// returns: the bucket starts covered by the window ending at end.
func Sliding(end, size, bucket int64) (starts []int64) {
	for s := Tumbling(end, bucket) - size; s < Tumbling(end, bucket); s += bucket {
		starts = append(starts, s)
	}
	return starts
}

// Session: no fixed size. A session lasts until there is a gap of more than
// `gap` without events. times must be sorted.
func Session(times []int64, gap int64) (sessions [][]int64) {
	for i, t := range times {
		if i == 0 || t-times[i-1] > gap {
			sessions = append(sessions, nil)
		}
		sessions[len(sessions)-1] = append(sessions[len(sessions)-1], t)
	}
	return sessions
}

func mod(a, b int64) int64 { return (a%b + b) % b }

// Watermark is the aggregator's belief "I have now seen everything up to time
// W". It trails the newest event time by a fixed delay, to give stragglers a
// chance. A longer delay misses fewer events but publishes results later.
type Watermark struct {
	Delay   int64
	MaxSeen int64
}

func (w *Watermark) Observe(eventTime int64) { w.MaxSeen = max(w.MaxSeen, eventTime) }
func (w Watermark) Current() int64           { return w.MaxSeen - w.Delay }
