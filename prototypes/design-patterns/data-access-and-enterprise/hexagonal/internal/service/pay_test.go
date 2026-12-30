package service_test

import (
	"errors"
	"testing"

	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/gateway"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/port"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/repository"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/service"
)

func TestSameRulesWithEveryProcessor(t *testing.T) {
	for _, proc := range []port.Processor{&gateway.Alpha{}, gateway.Beta{}} {
		s := service.New(repository.NewMemory(), proc)
		a, err := s.Pay("k", 500)
		if err != nil {
			t.Fatal(err)
		}
		if b, err := s.Pay("k", 500); err != nil || a != b {
			t.Fatal("retry not idempotent", b, err)
		}
		if _, err := s.Pay("k", 600); !errors.Is(err, domain.ErrMismatch) {
			t.Fatal(err)
		}
		if _, err := s.Pay("big", 100_000_000); !errors.Is(err, domain.ErrDeclined) {
			t.Fatal(err)
		}
		if _, err := s.Pay("", 1); !errors.Is(err, domain.ErrInvalid) {
			t.Fatal(err)
		}
	}
}
