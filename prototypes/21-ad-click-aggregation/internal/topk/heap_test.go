package topk

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"prototypes/21-ad-click-aggregation/internal/domain"
)

func TestMatchesFullSort(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1))
	var all []domain.AdCount
	h := New(10)
	for i := range 1000 {
		x := domain.AdCount{AdID: fmt.Sprintf("ad%04d", i), Count: rng.Int64N(200)}
		all = append(all, x)
		h.Offer(x)
	}
	slices.SortFunc(all, func(a, b domain.AdCount) int {
		if less(b, a) {
			return -1
		}
		return 1
	})
	if !slices.Equal(h.Sorted(), all[:10]) {
		t.Fatal(h.Sorted(), all[:10])
	}
}
