package service

// Spider trap defence. A trap is an endless supply of distinct URLs: a calendar
// with a "next month" link, or a broken relative link that yields /a/b/a/b/...
// Content hashing does not help, since every page really is different. We can
// only bound things, and every bound can also cut off honest pages.

import "strings"

// Limits bound what the URL filter accepts. A zero value disables a rule.
type Limits struct {
	MaxURLLength int
	MaxDepth     int // links followed from a seed
	MaxRepeats   int // times one path segment may appear
	HostBudget   int // URLs accepted per host
}

// DefaultLimits are generous for the fake web's honest sites.
var DefaultLimits = Limits{MaxURLLength: 100, MaxDepth: 10, MaxRepeats: 2, HostBudget: 80}

// Check returns the name of the rule that rejects the URL, or "".
func (l Limits) Check(url string, depth, hostCount int) string {
	switch {
	case l.MaxURLLength > 0 && len(url) > l.MaxURLLength:
		return "url-too-long"
	case l.MaxDepth > 0 && depth > l.MaxDepth:
		return "too-deep"
	case l.HostBudget > 0 && hostCount >= l.HostBudget:
		return "host-budget"
	}
	if l.MaxRepeats > 0 {
		seen := map[string]int{}
		parts := strings.Split(url, "/")
		for _, seg := range parts[min(3, len(parts)):] { // skip scheme and host
			seen[seg]++
			if seg != "" && seen[seg] > l.MaxRepeats {
				return "repeating-path"
			}
		}
	}
	return ""
}
