package capacity

import (
	"math"
	"testing"
)

func TestTwitterEstimateMatchesChapter(t *testing.T) {
	e := TwitterExample().Estimate()
	near := func(name string, got, want float64) {
		if math.Abs(got-want)/want > 0.02 {
			t.Errorf("%s = %g, want about %g", name, got, want)
		}
	}
	near("write qps", e.WriteQPS, 3500)
	near("media/day", e.MediaPerDay, 30e12)
	near("media 5y", e.MediaTotal, 55e15)
	near("99.9% downtime hours", DowntimePerYear(0.999)/3600, 8.76)
}
