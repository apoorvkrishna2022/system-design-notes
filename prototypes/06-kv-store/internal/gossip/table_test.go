package gossip

import "testing"

func TestFreshHeartbeatSpreadsAndSilenceIsSuspected(t *testing.T) {
	a, b := New(), New()
	a.Track("c", 0)
	b.Track("c", 0)
	c := New()
	c.Beat("c", 1, 1)
	c.SendTo(a, 1)
	a.SendTo(b, 5) // b hears about c second hand
	if b.Suspects("c", 10, 5) || !b.Suspects("c", 11, 5) {
		t.Fatal("wrong suspicion window")
	}
	a.SendTo(b, 20) // stale news must not refresh
	if !b.Suspects("c", 20, 5) {
		t.Fatal("old heartbeat revived a node")
	}
	restarted := New()
	restarted.Beat("c", 2, 21)
	restarted.SendTo(b, 21)
	if b.Suspects("c", 21, 5) {
		t.Fatal("new generation must be accepted")
	}
}
