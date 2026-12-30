package service

import (
	"errors"
	"math"
	"testing"

	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/repository"
)

func TestPlaceOrder(t *testing.T) {
	repo := repository.NewMemory(map[string]int64{"tv": 40_000}, map[string]int{"tv": 2})
	sent := 0
	c := NewCheckout(repo, func(string, string) { sent++ })
	for _, tc := range []struct {
		qty  int
		want error
	}{{0, domain.ErrBadRequest}, {3, domain.ErrOverLimit}, {math.MaxInt, domain.ErrOverLimit},
		{2, nil}, {1, domain.ErrOutOfStock}} {
		if _, err := c.PlaceOrder("a", "tv", tc.qty); !errors.Is(err, tc.want) {
			t.Fatal(tc.qty, err)
		}
	}
	if sent != 1 || len(repo.Orders()) != 1 {
		t.Fatal(sent, repo.Orders())
	}
}
