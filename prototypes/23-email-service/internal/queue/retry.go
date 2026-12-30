package queue

import (
	"math/rand/v2"
	"time"
)

// Policy: the delay doubles with every attempt up to Max. MaxAttempts is when the
// handler should give up.
type Policy struct {
	Base, Max   time.Duration
	MaxAttempts int
}

// Delay adds +/-20% jitter so thousands of jobs for one dead server do not all
// come back in the same instant.
func (p Policy) Delay(attempt int) time.Duration {
	d := p.Base
	for i := 1; i < attempt && d < p.Max; i++ {
		d *= 2
	}
	d = min(d, p.Max)
	return d - d/5 + rand.N(d*2/5+1)
}
