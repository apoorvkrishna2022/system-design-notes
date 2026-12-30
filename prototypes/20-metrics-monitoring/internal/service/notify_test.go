package service

import (
	"path/filepath"
	"testing"

	"prototypes/20-metrics-monitoring/internal/channel"
	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/repository"
)

// When one member of a group recovers, the others must be re-announced once,
// not once more on the next flush.
func TestPartialResolveDoesNotRepeatNotification(t *testing.T) {
	ch := &channel.Fake{ID: "c"}
	m, err := NewManager(repository.FileOutbox{Path: filepath.Join(t.TempDir(), "o.json")}, ch)
	if err != nil {
		t.Fatal(err)
	}
	m.Routes["page"], m.GroupWait = "c", 0
	alert := func(instance string, s domain.State) domain.Alert {
		return domain.Alert{Labels: domain.Labels{"alertname": "R", "severity": "page", "instance": instance}, State: s}
	}
	step := func(at int64, alerts ...domain.Alert) {
		m.Receive(alerts, at)
		if err := m.Flush(at); err != nil {
			t.Fatal(err)
		}
		if err := m.Deliver(at); err != nil {
			t.Fatal(err)
		}
	}
	step(0, alert("a", domain.Firing), alert("b", domain.Firing))
	step(1, alert("a", domain.Resolved), alert("b", domain.Firing))
	step(2, alert("b", domain.Firing))
	step(3, alert("b", domain.Firing))
	if sent := ch.Sent(); len(sent) != 2 {
		t.Fatalf("want 2 notifications, got %d: %+v", len(sent), sent)
	}
}
