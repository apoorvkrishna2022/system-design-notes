// Package loadgen makes repeatable click traffic with the problems of the real
// world: network delays, a few very late events, and resends.
package loadgen

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"

	"prototypes/21-ad-click-aggregation/internal/domain"
)

type Options struct {
	Seed      uint64
	Clicks    int
	Ads       int
	Start     int64
	Duration  int64
	HotShare  float64 // fraction of clicks that go to ad-000
	DupShare  float64 // fraction that is sent twice
	LateShare float64 // fraction delayed by 1-5 minutes (phones offline)
}

// Generate returns clicks in ARRIVAL order.
func Generate(o Options) []domain.Click {
	rng := rand.New(rand.NewPCG(o.Seed, 7))
	out := make([]domain.Click, 0, o.Clicks)
	for i := range o.Clicks {
		// Two random numbers multiplied: low ids are much more popular.
		ad := int(float64(o.Ads) * rng.Float64() * rng.Float64())
		if rng.Float64() < o.HotShare {
			ad = 0
		}
		event := o.Start + rng.Int64N(o.Duration)
		delay := rng.Int64N(2 * domain.Second)
		switch r := rng.Float64(); {
		case r < o.LateShare:
			delay = domain.Minute + rng.Int64N(4*domain.Minute)
		case r < 0.1:
			delay = rng.Int64N(20 * domain.Second)
		}
		c := domain.Click{ID: fmt.Sprintf("c%d-%d", o.Seed, i), AdID: fmt.Sprintf("ad-%03d", ad),
			UserID: fmt.Sprintf("u%d", rng.IntN(500)), IP: fmt.Sprintf("10.0.%d.%d", rng.IntN(20), rng.IntN(250)),
			Country: []string{"US", "US", "IN", "GB"}[rng.IntN(4)], EventTime: event, IngestTime: event + delay}
		out = append(out, c)
		if rng.Float64() < o.DupShare {
			c.IngestTime += rng.Int64N(3 * domain.Second) // client retry
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b domain.Click) int { return cmp.Compare(a.IngestTime, b.IngestTime) })
	return out
}
