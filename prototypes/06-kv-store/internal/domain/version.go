package domain

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// VClock is a vector clock: for each server, how many of its updates this
// version has seen.
type VClock map[string]uint64

// Order is how two clocks relate.
type Order int

// The four possible relations.
const (
	Equal Order = iota
	Before
	After
	Concurrent // neither saw the other: a conflict
)

func (o Order) String() string { return [...]string{"equal", "before", "after", "CONCURRENT"}[o] }

// Compare: a is Before b if every counter in a is <= the one in b (and they
// differ). If each has some counter larger than the other, they are concurrent.
func (a VClock) Compare(b VClock) Order {
	less, more := false, false
	for n, v := range a {
		if v > b[n] {
			more = true
		}
	}
	for n, v := range b {
		if v > a[n] {
			less = true
		}
	}
	switch {
	case less && more:
		return Concurrent
	case less:
		return Before
	case more:
		return After
	}
	return Equal
}

// Merge returns the element-wise maximum: "everything either one has seen".
func (a VClock) Merge(b VClock) VClock {
	out := VClock{}
	maps.Copy(out, a)
	for n, v := range b {
		out[n] = max(out[n], v)
	}
	return out
}

func (a VClock) String() string {
	var parts []string
	for _, n := range slices.Sorted(maps.Keys(a)) {
		parts = append(parts, fmt.Sprintf("%s:%d", n, a[n]))
	}
	return "[" + strings.Join(parts, " ") + "]"
}

// Dot names one single write: the Nth write coordinated by Node.
type Dot struct {
	Node string `json:"n"`
	N    uint64 `json:"c"`
}

// Version is one stored value of a key. Its history is kept as two parts: Past
// (what the writing client had read) and Dot (this write itself). Keeping the
// dot apart is called a "dotted version vector". With a plain vector clock, two
// clients that write through the SAME server after reading the same value would
// look like one overwriting the other; with dots they are correctly siblings.
type Version struct {
	Value   string `json:"v"`
	Deleted bool   `json:"d,omitempty"` // tombstone
	Past    VClock `json:"p,omitempty"`
	Dot     Dot    `json:"dot"`
}

// Clock is the version's full vector clock.
func (v Version) Clock() VClock { return v.Past.Merge(VClock{v.Dot.Node: v.Dot.N}) }

// Obsoletes reports whether the writer of w had already seen v.
func (w Version) Obsoletes(v Version) bool { return w.Past[v.Dot.Node] >= v.Dot.N }

// Reconcile unions two sets of versions and drops every version that another
// one has seen. What remains are the siblings: truly concurrent writes. It is
// commutative and idempotent, so replicas converge whatever order messages
// arrive in. The result is sorted: equal sets encode to equal bytes.
func Reconcile(a, b []Version) []Version {
	all := slices.Concat(a, b)
	slices.SortFunc(all, func(x, y Version) int {
		return cmp.Or(cmp.Compare(x.Dot.Node, y.Dot.Node), cmp.Compare(x.Dot.N, y.Dot.N))
	})
	all = slices.CompactFunc(all, func(x, y Version) bool { return x.Dot == y.Dot })
	var out []Version
	for _, v := range all {
		if !slices.ContainsFunc(all, func(w Version) bool { return w.Dot != v.Dot && w.Obsoletes(v) }) {
			out = append(out, v)
		}
	}
	return out
}

// ContextOf is what a client hands back on its next write: proof of everything
// it has read.
func ContextOf(vs []Version) VClock {
	ctx := VClock{}
	for _, v := range vs {
		ctx = ctx.Merge(v.Clock())
	}
	return ctx
}

// Values lists the live (not deleted) sibling values.
func Values(vs []Version) []string {
	out := []string{}
	for _, v := range vs {
		if !v.Deleted {
			out = append(out, v.Value)
		}
	}
	return out
}
