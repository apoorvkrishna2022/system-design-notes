package mobile

import (
	"errors"
	"testing"

	"prototypes/18-maps-navigation/internal/domain"
)

func TestNoLossAcrossOutageWithBackoff(t *testing.T) {
	var now int64
	got := 0
	b := &Batcher{Upload: func(s []domain.Sample) error {
		if now < 300 {
			return errors.New("down")
		}
		got += len(s)
		return nil
	}}
	for now = 1; now <= 400; now++ {
		b.Add(domain.Sample{TS: now})
	}
	b.Flush(400)
	if got != 400 || b.Pending() != 0 {
		t.Fatal(got, b.Pending())
	}
	if b.Failures > 15 {
		t.Fatal("no backoff:", b.Failures, "failures in a 300 s outage")
	}
}

func TestPhonesFailingTogetherRetryAtDifferentTimes(t *testing.T) {
	when := map[int64]bool{}
	for range 100 {
		b := &Batcher{Upload: func([]domain.Sample) error { return errors.New("down") }}
		b.buf = []domain.Sample{{TS: 1}}
		for range 8 { // grow the backoff to its cap
			b.Flush(1000)
		}
		when[b.nextSend] = true
	}
	if len(when) < 10 {
		t.Fatalf("100 phones retry at only %d distinct instants", len(when))
	}
}
