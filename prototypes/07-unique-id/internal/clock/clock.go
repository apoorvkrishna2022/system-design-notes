// Package clock abstracts the wall clock so that time can be made to jump.
package clock

import (
	"sync"
	"time"
)

// Clock is the machine's wall clock, the thing NTP adjusts. It is an interface
// so that tests and the demo can make time jump backwards on purpose.
type Clock interface {
	NowMillis() int64
	Sleep(d time.Duration)
}

// System reads the real wall clock plus an adjustable offset, which the
// HTTP server uses to inject clock skew.
type System struct {
	mu     sync.Mutex
	offset int64
}

// NowMillis is Unix time in milliseconds (plus the injected offset).
func (c *System) NowMillis() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Now().UnixMilli() + c.offset
}

// Sleep really sleeps.
func (c *System) Sleep(d time.Duration) { time.Sleep(d) }

// Skew shifts the clock, like a sudden NTP correction.
func (c *System) Skew(ms int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.offset += ms
}

// Sim only moves when told to, which makes clock bugs reproducible.
type Sim struct {
	mu  sync.Mutex
	now int64
}

// NewSim starts at the given Unix millisecond.
func NewSim(start int64) *Sim { return &Sim{now: start} }

// NowMillis returns the simulated time.
func (c *Sim) NowMillis() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Sleep advances simulated time instead of waiting.
func (c *Sim) Sleep(d time.Duration) { c.Advance(max(d.Milliseconds(), 1)) }

// Advance moves time forwards, or backwards with a negative argument.
func (c *Sim) Advance(ms int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now += ms
}
