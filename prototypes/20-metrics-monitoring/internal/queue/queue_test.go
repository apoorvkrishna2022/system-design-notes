package queue

import (
	"errors"
	"strconv"
	"testing"

	"prototypes/20-metrics-monitoring/internal/domain"
)

func TestKeepsDataDuringOutage(t *testing.T) {
	q := New(3)
	for i := range 100 {
		q.Publish(domain.LabeledSample{Labels: domain.Labels{"h": strconv.Itoa(i % 5)}, Sample: domain.Sample{T: int64(i)}})
	}
	down := func(domain.LabeledSample) error { return domain.ErrDown }
	if _, err := q.Drain(down); !errors.Is(err, domain.ErrDown) || q.Lag() != 100 {
		t.Fatal(err, q.Lag())
	}
	last := map[string]int64{}
	n, err := q.Drain(func(s domain.LabeledSample) error {
		if prev, ok := last[s.Labels["h"]]; ok && s.T <= prev {
			t.Fatal("order within a series broken")
		}
		last[s.Labels["h"]] = s.T
		return nil
	})
	if n != 100 || err != nil || q.Lag() != 0 {
		t.Fatal(n, err)
	}
}
