package topk

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"prototypes/13-search-autocomplete/internal/domain"
)

func TestMatchesFullSort(t *testing.T) {
	var all []domain.Suggestion
	s := New(10)
	for i := 0; i < 1000; i++ {
		x := domain.Suggestion{Query: fmt.Sprint(i), Score: float64(rand.IntN(50))}
		all = append(all, x)
		s.Offer(x)
	}
	slices.SortFunc(all, func(a, b domain.Suggestion) int {
		if domain.Better(a, b) {
			return -1
		}
		return 1
	})
	if !slices.Equal(s.Sorted(), all[:10]) {
		t.Fatal("heap selection differs from sorting")
	}
}
