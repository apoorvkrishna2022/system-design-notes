// Package domain holds the rate limiting entities. It imports no other package
// of this project.
package domain

import (
	"errors"
	"time"
)

// Decision is everything a gateway needs to answer a request.
type Decision struct {
	Allowed    bool
	Limit      int
	Remaining  int
	RetryAfter time.Duration // how long a rejected caller should wait
	Reset      time.Duration // until the full quota is available again
	Delay      time.Duration // leaky bucket only: wait in the queue before forwarding
}

// Spec is a quota: Limit requests per Window. Burst is the bucket capacity or
// queue length for the two bucket algorithms (default: Limit).
type Spec struct {
	Algorithm string
	Limit     int
	Window    time.Duration
	Burst     int
}

// Rule says which requests a Spec applies to and whom it counts.
type Rule struct {
	Name       string
	PathPrefix string
	Key        string // "api_key" or "ip"
	Spec       Spec
	Shadow     bool // count violations but do not block
	FailClosed bool // reject when the counter store is down
}

// Config is the whole rule set.
type Config struct {
	Rules []Rule
	// MaxConcurrentPerClient caps requests in progress for one client, and
	// Capacity/ReservedForCritical drive the load shedder.
	MaxConcurrentPerClient int
	Capacity               int
	ReservedForCritical    float64
}

var (
	ErrTooConcurrent = errors.New("too many concurrent requests")
	ErrOverloaded    = errors.New("overloaded, shedding non-critical traffic")
	ErrLimiterDown   = errors.New("rate limiter unavailable")
)
