package repository

import (
	"testing"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
)

func TestMemoryAppliesAChangedRule(t *testing.T) {
	m := NewMemory()
	spec := domain.Spec{Algorithm: "fixed_window", Limit: 1, Window: time.Hour}
	m.Take("k", spec)
	spec.Limit = 5
	if d, err := m.Take("k", spec); err != nil || !d.Allowed || d.Limit != 5 {
		t.Fatalf("old limit still enforced: %+v %v", d, err)
	}
}
