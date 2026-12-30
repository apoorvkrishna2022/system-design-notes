package marketdata

import (
	"testing"
	"time"

	"prototypes/28-stock-exchange/internal/domain"
)

func TestCandlesRingAndGapRecovery(t *testing.T) {
	p := NewPublisher(time.Second)
	sub := &Subscriber{Lose: func(s uint64) bool { return s%3 == 0 }}
	p.Feed.Subscribe(sub)
	for i := range 500 {
		p.Publish(domain.Event{Type: domain.Traded, Symbol: "A", Side: domain.Buy, Price: int64(i), Qty: 1,
			Time: int64(i) * int64(time.Second/2)})
	}
	p.Publish(domain.Event{Type: domain.Accepted, Symbol: "B", Side: domain.Buy, Price: 1, Qty: 1}) // packet 501 is dropped
	if len(sub.Received) != 500 {
		t.Fatal(len(sub.Received))
	}
	p.Feed.Heartbeat()
	c := p.Candles("A")
	if len(c) != 120 || c[119].Open != 498 || c[119].Close != 499 || c[119].Volume != 2 {
		t.Fatal(len(c), c[len(c)-1])
	}
	if len(sub.Received) != 501 || sub.Lost != 0 || sub.Gaps == 0 {
		t.Fatal(len(sub.Received), sub.Gaps, sub.Lost)
	}
}
