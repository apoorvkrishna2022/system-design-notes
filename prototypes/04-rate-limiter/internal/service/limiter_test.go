package service

import (
	"errors"
	"testing"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/repository"
)

type brokenStore struct{}

func (brokenStore) Take(string, domain.Spec) (domain.Decision, error) {
	return domain.Decision{}, errors.New("connection refused")
}

func newService(t *testing.T, store repository.LimiterRepository, rules string) *Limiter {
	t.Helper()
	r, err := repository.NewRules([]byte(rules))
	if err != nil {
		t.Fatal(err)
	}
	return New(store, r)
}

func TestFailOpenAndFailClosed(t *testing.T) {
	s := newService(t, brokenStore{}, repository.DefaultRules)
	if _, err := s.Check("/v1/orders", Identity{APIKey: "a"}); err != nil {
		t.Errorf("should fail open: %v", err)
	}
	if _, err := s.Check("/login", Identity{IP: "1.2.3.4"}); !errors.Is(err, domain.ErrLimiterDown) {
		t.Errorf("login should fail closed: %v", err)
	}
}

func TestShadowModeCountsButDoesNotBlock(t *testing.T) {
	s := newService(t, repository.NewMemory(), `{"rules":[{"name":"r","path_prefix":"/","key":"ip",
		"algorithm":"fixed_window","limit":1,"window":"1h","shadow":true}]}`)
	for i := 0; i < 3; i++ {
		res, err := s.Check("/x", Identity{IP: "a"})
		if err != nil || res.Decision != nil && !res.Decision.Allowed {
			t.Fatal("blocked in shadow mode")
		}
	}
	if got := s.Stats.Shadowed.Load(); got != 2 {
		t.Fatalf("shadowed %d, want 2", got)
	}
}

func TestSheddingKeepsRoomForCriticalRequests(t *testing.T) {
	s := newService(t, repository.NewMemory(), `{"capacity":4,"reserved_for_critical":0.5,"rules":[]}`)
	for i := 0; i < 2; i++ {
		if _, err := s.Admit("/v1/report", Identity{IP: "a"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Admit("/v1/report", Identity{IP: "a"}); !errors.Is(err, domain.ErrOverloaded) {
		t.Fatal("third report should be shed")
	}
	if _, err := s.Admit("/v1/charges", Identity{IP: "a"}); err != nil {
		t.Fatal("charge should use reserved capacity:", err)
	}
}
