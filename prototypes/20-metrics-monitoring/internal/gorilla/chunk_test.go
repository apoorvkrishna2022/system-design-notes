package gorilla

import (
	"math"
	"math/rand/v2"
	"testing"

	"prototypes/20-metrics-monitoring/internal/domain"
)

func TestRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	c := &Chunk{}
	var want []domain.Sample
	ts := int64(1_700_000_000_000)
	for i := range 5000 {
		ts += []int64{10_000, 10_000, 10_001, 9_000, 3_600_000, 1, 40 * domain.Day}[rng.IntN(7)]
		v := []float64{0, 1, -1, math.Inf(1), math.MaxFloat64, rng.NormFloat64(), float64(i)}[rng.IntN(7)]
		want = append(want, domain.Sample{T: ts, V: v})
		c.Append(ts, v)
	}
	got, err := c.Samples()
	if err != nil || len(got) != len(want) {
		t.Fatal(len(got), err)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sample %d: %v != %v", i, got[i], want[i])
		}
	}
}
