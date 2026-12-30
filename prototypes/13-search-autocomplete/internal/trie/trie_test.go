package trie

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"prototypes/13-search-autocomplete/internal/domain"
)

func TestCacheAgreesWithTraversal(t *testing.T) {
	var items []domain.Suggestion
	for i := 0; i < 3000; i++ {
		q := ""
		for j := 0; j < 1+rand.IntN(6); j++ {
			q += string(rune('a' + rand.IntN(4)))
		}
		items = append(items, domain.Suggestion{Query: q, Score: float64(1 + rand.IntN(9))})
	}
	tr := Build(items, 5)
	for i := 0; i < 500; i++ {
		p := fmt.Sprintf("%.*s", rand.IntN(4), items[i].Query)
		slow, _ := tr.TopByTraversal(p, 5)
		if !slices.Equal(tr.Top(p, 5), slow) {
			t.Fatal(p, tr.Top(p, 5), slow)
		}
	}
	if tr.Top("zzz", 5) != nil {
		t.Fatal("unknown prefix")
	}
}
