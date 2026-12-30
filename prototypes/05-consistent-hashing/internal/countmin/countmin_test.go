package countmin

import (
	"testing"

	"prototypes/05-consistent-hashing/internal/workload"
)

func TestNeverUnderestimates(t *testing.T) {
	s := New(64)
	truth := map[string]uint32{}
	for _, k := range workload.Zipf(workload.Keys(500), 5000, 1, 1) {
		truth[k]++
		if est := s.Add(k); est < truth[k] {
			t.Fatalf("underestimate for %s: %d < %d", k, est, truth[k])
		}
	}
}
