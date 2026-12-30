// Package domain holds the vocabulary of the monitoring system. It imports no
// other layer. All times are unix milliseconds.
package domain

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	Second = int64(1000)
	Minute = 60 * Second
	Hour   = 60 * Minute
	Day    = 24 * Hour
)

// Labels identify a time series together with the metric name (stored under
// NameLabel). Every distinct combination is a separate series.
type Labels map[string]string

const NameLabel = "__name__"

// String is the canonical form: keys sorted, so equal label sets give equal
// strings. It doubles as the series key and as the alert fingerprint.
func (l Labels) String() string {
	var b strings.Builder
	b.WriteString(l[NameLabel])
	b.WriteByte('{')
	sep := ""
	for _, k := range slices.Sorted(maps.Keys(l)) {
		if k != NameLabel {
			fmt.Fprintf(&b, "%s%s=%s", sep, k, strconv.Quote(l[k]))
			sep = ","
		}
	}
	b.WriteByte('}')
	return b.String()
}

func (l Labels) Clone() Labels { return maps.Clone(l) }

// Matcher is one condition in a selector.
type Matcher struct {
	Name, Value string
	Negate      bool
}

func (m Matcher) Matches(l Labels) bool { return (l[m.Name] == m.Value) != m.Negate }

// Sample is one measurement.
type Sample struct {
	T int64
	V float64
}

// LabeledSample is a sample on its way to storage.
type LabeledSample struct {
	Labels Labels
	Sample
}

// Point is a sample or a downsampled bucket of samples. Keeping count and sum
// (not the average) means averages of several buckets stay exact.
type Point struct {
	T                          int64
	Count                      int
	Sum, Min, Max, First, Last float64
}

func PointOf(s Sample) Point { return Point{s.T, 1, s.V, s.V, s.V, s.V, s.V} }

// Merge folds a later point into p.
func (p *Point) Merge(q Point) {
	p.Count += q.Count
	p.Sum += q.Sum
	p.Min, p.Max, p.Last = min(p.Min, q.Min), max(p.Max, q.Max), q.Last
}

// SeriesData is what storage returns for one series.
type SeriesData struct {
	Labels Labels
	Points []Point
}

// Value is one element of a query result.
type Value struct {
	Labels Labels
	V      float64
}

// Query is a parsed expression.
type Query struct {
	Agg      string // sum avg max min count, or ""
	By       []string
	Func     string // rate avg_over_time max_over_time, or "" (latest value)
	Matchers []Matcher
	Range    int64
	Op       string // ">" "<" or ""
	Limit    float64
}

// Stats reports how much is stored in each tier.
type Stats struct {
	Series, Raw, Minutes, Hours, RawBytes, Rejected int
}

// Target is one thing to scrape.
type Target struct {
	Instance, URL string
	Labels        Labels
}

// Rule is an alerting rule.
type Rule struct {
	Name, Expr, Severity string
	For, KeepFiringFor   int64
}

type State string

const (
	Pending  State = "pending"
	Firing   State = "firing"
	Resolved State = "resolved"
)

// Alert is one active instance of a rule.
type Alert struct {
	Labels Labels
	State  State
	Value  float64
	Since  int64 // when the condition first became true
}

// Notification is a message owed to a channel.
type Notification struct {
	ID       string // idempotency key: receivers can drop repeats
	Channel  string
	Text     string
	Attempts int
	NextTry  int64
	Done     bool
}

// Silence mutes matching alerts until a time.
type Silence struct {
	Matchers []Matcher
	Until    int64
}

var (
	ErrDown        = errors.New("time-series database unavailable")
	ErrCardinality = errors.New("too many series for metric (label cardinality)")
	ErrOld         = errors.New("sample is not newer than the series head")
)
