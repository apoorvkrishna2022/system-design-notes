package service

import (
	"math"
	"regexp"
	"strings"
)

var (
	email = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	card  = regexp.MustCompile(`\b\d(?:[ -]?\d){12,15}\b`)
)

// Redact removes obvious personal data before anything is stored or judged. It
// is a narrow filter, not a complete one.
func Redact(s string) string {
	return card.ReplaceAllString(email.ReplaceAllString(s, "[email]"), "[number]")
}

// CheapChecks need no reference answer and no model, so they run on 100% of
// traffic.
func CheapChecks(reply string) []string {
	var flags []string
	low := strings.ToLower(reply)
	if strings.TrimSpace(reply) == "" {
		flags = append(flags, "empty")
	}
	if Redact(reply) != reply {
		flags = append(flags, "pii")
	}
	for _, p := range []string{"i cannot", "i can't", "i am unable"} {
		if strings.Contains(low, p) {
			flags = append(flags, "refusal")
			break
		}
	}
	return flags
}

// Window is a sliding failure rate over the last N events, kept as a circular
// buffer with a running count, so each update is O(1).
type Window struct {
	buf           []bool
	next, n, bads int
}

// NewWindow covers size events.
func NewWindow(size int) *Window { return &Window{buf: make([]bool, max(size, 1))} }

// Add records one event and returns the rate and whether the window is full.
func (w *Window) Add(bad bool) (float64, bool) {
	if w.n == len(w.buf) {
		if w.buf[w.next] {
			w.bads--
		}
	} else {
		w.n++
	}
	w.buf[w.next] = bad
	if bad {
		w.bads++
	}
	w.next = (w.next + 1) % len(w.buf)
	return float64(w.bads) / float64(w.n), w.n == len(w.buf)
}

// PSI is the population stability index between two category distributions:
// sum of (now-before)*ln(now/before). A common rule of thumb reads above 0.25
// as a large shift. Zero shares are floored to keep the logarithm finite.
func PSI(before, now map[string]int) float64 {
	keys := map[string]bool{}
	var nb, nn int
	for k, v := range before {
		keys[k], nb = true, nb+v
	}
	for k, v := range now {
		keys[k], nn = true, nn+v
	}
	if nb == 0 || nn == 0 {
		return 0
	}
	sum := 0.0
	for k := range keys {
		p := max(float64(before[k])/float64(nb), 1e-4)
		q := max(float64(now[k])/float64(nn), 1e-4)
		sum += (q - p) * math.Log(q/p)
	}
	return sum
}
