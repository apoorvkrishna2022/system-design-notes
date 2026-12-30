package service

import (
	"errors"
	"testing"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/repository"
)

func TestReloadedRuleOverridesCachedRejection(t *testing.T) {
	rule := func(limit string) string {
		return `{"rules":[{"name":"r","path_prefix":"/","key":"ip","algorithm":"fixed_window","limit":` + limit + `,"window":"1h"}]}`
	}
	s := newService(t, repository.NewMemory(), rule("1"))
	id := Identity{IP: "a"}
	s.Check("/x", id)
	if res, _ := s.Check("/x", id); res.Decision.Allowed {
		t.Fatal("limit 1 not enforced")
	}
	if _, err := s.Rules.Save([]byte(rule("100"))); err != nil {
		t.Fatal(err)
	}
	if res, _ := s.Check("/x", id); !res.Decision.Allowed {
		t.Fatal("still blocked by the old rule")
	}
}

func TestReleaseFreesConcurrencyAndCapacity(t *testing.T) {
	s := newService(t, repository.NewMemory(), `{"max_concurrent_per_client":1,"capacity":1,"rules":[]}`)
	a, b := Identity{IP: "a"}, Identity{IP: "b"}
	release, err := s.Admit("/v1/charges", a)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Admit("/v1/charges", a); !errors.Is(err, domain.ErrTooConcurrent) {
		t.Fatal("per-client cap not enforced:", err)
	}
	if _, err := s.Admit("/v1/charges", b); !errors.Is(err, domain.ErrOverloaded) {
		t.Fatal("capacity not enforced:", err)
	}
	release()
	if _, err := s.Admit("/v1/charges", a); err != nil {
		t.Fatal("slot not freed:", err)
	}
}
