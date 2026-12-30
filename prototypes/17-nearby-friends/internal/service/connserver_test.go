package service_test

import (
	"testing"
	"time"

	"prototypes/17-nearby-friends/internal/clock"
	"prototypes/17-nearby-friends/internal/demo"
	"prototypes/17-nearby-friends/internal/domain"
	"prototypes/17-nearby-friends/internal/service"
)

// A node that restarts faster than its lease still lost all subscriptions.
func TestQuickRestartResubscribes(t *testing.T) {
	app, err := demo.Build(t.TempDir(), &clock.Clock{})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	app.AddFriend("a", "b")
	sess, _ := app.Pick("a").Connect("a", domain.Loc{Lat: 1, Lon: 1}, false)
	app.Pick("b").Connect("b", domain.Loc{Lat: 1, Lon: 1}, false)
	sess.Out.Pop()
	n := app.Bus.Node(service.UserChannel("b"))
	n.SetUp(false)
	n.SetUp(true)
	app.Bus.Heartbeat()
	app.Pick("b").Update("b", domain.Loc{Lat: 1.001, Lon: 1})
	got := make(chan domain.Event, 1)
	go func() { ev, _ := sess.Out.Pop(); got <- ev }()
	select {
	case ev := <-got:
		if ev.User != "b" {
			t.Fatal(ev)
		}
	case <-time.After(time.Second):
		t.Fatal("subscription was not restored")
	}
}
