// Package domain holds the vocabulary of click aggregation. It imports no
// other layer. Times are unix milliseconds.
package domain

import "errors"

const (
	Second = int64(1000)
	Minute = 60 * Second
)

// Click is one raw ad click. EventTime is stamped where the click happened;
// IngestTime is when the pipeline received it (the "processing time" clock).
type Click struct {
	ID         string // unique per click; a resend carries the same id
	AdID       string
	UserID     string
	IP         string
	Country    string
	EventTime  int64
	IngestTime int64
}

// Key addresses one aggregated number: the star schema of the chapter.
type Key struct {
	Minute int64 // start of the 1-minute tumbling window
	AdID   string
	Filter string // "all", "us", "non_us"
}

// Row is an increment to one aggregated number.
type Row struct {
	Key   Key
	Delta int64
}

// Checkpoint is everything one partition's aggregator has to persist together:
// how far it read, what it produced, and what it still holds in memory.
type Checkpoint struct {
	Partition int
	Offset    int    // next input offset to read
	Rows      []Row  // results emitted since the previous checkpoint
	State     []byte // open windows, watermark, dedup ids
}

// AdCount is one entry of a top-N list.
type AdCount struct {
	AdID  string `json:"ad_id"`
	Count int64  `json:"count"`
}

// Filter is a predefined dimension, aggregated in advance.
type Filter struct {
	ID    string
	Match func(Click) bool
}

// Filters are the pre-aggregated views.
var Filters = []Filter{
	{"all", func(Click) bool { return true }},
	{"us", func(c Click) bool { return c.Country == "US" }},
	{"non_us", func(c Click) bool { return c.Country != "US" }},
}

// ErrCrash is an injected process crash.
var ErrCrash = errors.New("aggregator crashed")
