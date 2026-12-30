package repository

import (
	"errors"
	"testing"

	"prototypes/27-digital-wallet/internal/domain"
)

func TestFence(t *testing.T) {
	s := NewShard()
	s.Open("a", 100)
	s.Cancel("t", "a", -50) // empty rollback
	if err := s.Try("t", "a", -50); !errors.Is(err, domain.ErrSuspended) {
		t.Fatal(err)
	}
	if v, _ := s.Balance("a"); v != 100 {
		t.Fatal(v)
	}
	for range 2 { // duplicate Try and Cancel
		_ = s.Try("u", "a", -10)
	}
	for range 2 {
		s.Cancel("u", "a", -10)
	}
	if v, _ := s.Balance("a"); v != 100 {
		t.Fatal(v)
	}
	bad := &UnfencedShard{s}
	bad.Cancel("w", "a", -50)
	if v, _ := s.Balance("a"); v != 150 {
		t.Fatal("unfenced shard should invent money", v)
	}
}
