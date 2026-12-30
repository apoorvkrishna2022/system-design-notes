package retry

import (
	"testing"
	"time"
)

func TestBackoffGrowsIsCappedAndHonoursRetryAfter(t *testing.T) {
	p := Policy{Base: 100 * time.Millisecond, Max: time.Second}
	for attempt, ceil := range []time.Duration{100, 200, 400, 800, 1000, 1000} {
		c := ceil * time.Millisecond
		if d := p.Delay(attempt+1, 0); d < c/2 || d > c {
			t.Fatalf("attempt %d: %v outside [%v,%v]", attempt+1, d, c/2, c)
		}
	}
	if d := p.Delay(1, 5*time.Second); d != 5*time.Second {
		t.Fatalf("Retry-After ignored: %v", d)
	}
}
