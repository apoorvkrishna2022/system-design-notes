package service_test

import (
	"errors"
	"testing"
	"time"

	"prototypes/10-notification-system/internal/demo"
	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/provider"
	"prototypes/10-notification-system/internal/repository"
	"prototypes/10-notification-system/internal/service"
)

type slowEvents struct{ *repository.MemoryEvents }

func (e slowEvents) Record(name string) {
	time.Sleep(20 * time.Millisecond)
	e.MemoryEvents.Record(name)
}

// Once Wait says nothing is pending, the counters must already be complete.
func TestSentIsCountedBeforeDeliveryStopsBeingPending(t *testing.T) {
	events := slowEvents{repository.NewMemoryEvents()}
	d := service.NewDelivery(service.DeliveryConfig{
		Providers: map[domain.Channel]service.Provider{domain.SMS: provider.New(0, 0, 1)},
		Status:    repository.NewMemoryStatus(), Events: events, Log: repository.MemoryLog{}, WorkersPerChan: 1,
	})
	d.Start()
	defer d.Stop()
	d.Enqueue(domain.Delivery{ID: "e/sms/1", Channel: domain.SMS, To: "1"})
	if !d.Wait(time.Second) || events.Snapshot()["sent"] != 1 {
		t.Fatal(events.Snapshot())
	}
}

type brokenLog struct {
	repository.MemoryLog
	broken *bool
}

func (l brokenLog) SaveAccepted(string, []domain.Delivery) error {
	if *l.broken {
		return errors.New("disk full")
	}
	return nil
}

// Nothing is acknowledged or queued unless the log write succeeded, and the
// caller's retry with the same event id must then work.
func TestFailedLogWriteIsNotAcknowledged(t *testing.T) {
	broken := true
	s, _ := service.New(demo.Options(demo.SeedUsers(1), brokenLog{broken: &broken}, provider.Set(0, 0)))
	defer s.Close()
	if _, err := s.Accept(sale("e", "u0")); err == nil {
		t.Fatal("acknowledged without a log record")
	}
	if ready, _ := s.Delivery.Depth(domain.SMS); ready != 0 {
		t.Fatal("queued without a log record")
	}
	broken = false
	if _, err := s.Accept(sale("e", "u0")); err != nil {
		t.Fatal("retry rejected:", err)
	}
}
