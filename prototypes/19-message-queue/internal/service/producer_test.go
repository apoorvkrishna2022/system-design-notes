package service

import (
	"errors"
	"testing"
	"time"

	"prototypes/19-message-queue/internal/domain"
)

// A send whose outcome is unknown (written, but not acknowledged) must not make
// the broker mistake the NEXT message for a retry of it and silently drop it.
func TestNewMessageAfterFailedSendIsNotDeduplicated(t *testing.T) {
	c := testCluster(t, Config{MaxLag: 100})
	p := NewProducer(c)
	p.Retries = 0
	send(t, p, "a")
	c.Stall(1, true)
	c.Stall(2, true)
	if _, err := p.SendBatch("t", 0, []domain.Msg{{Value: []byte("b")}}); !errors.Is(err, domain.ErrAckTimeout) {
		t.Fatalf("want ack timeout, got %v", err)
	}
	c.Stall(1, false)
	c.Stall(2, false)
	send(t, p, "c")
	if got := values(t, c); got != "a b c " {
		t.Fatalf("acknowledged message missing: %q", got)
	}
}

// acks=all must not report success for a record that a failover discarded, even
// if another record has since been committed at the same offset.
func TestAcksAllFailsIfLeaderChangesWhileWaiting(t *testing.T) {
	c := testCluster(t, Config{MaxLag: 100, AckTimeout: 2 * time.Second})
	c.Stall(1, true)
	c.Stall(2, true)
	done := make(chan error)
	go func() {
		p := NewProducer(c)
		p.Retries = 0
		_, err := p.SendBatch("t", 0, []domain.Msg{{Value: []byte("doomed")}})
		done <- err
	}()
	for c.Describe("t")[0].LogEnd[0] == 0 {
		time.Sleep(time.Millisecond)
	}
	c.Kill(0) // the new leader never fetched "doomed"
	other := NewProducer(c)
	other.Acks = domain.AcksLeader
	send(t, other, "other")
	c.Stall(1, false)
	c.Stall(2, false)
	c.Tick()
	if err := <-done; err == nil {
		t.Fatalf("acknowledged a lost record; log holds %q", values(t, c))
	}
}
