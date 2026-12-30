package discovery

import (
	"testing"
	"time"
)

func TestPicksRegionThenLoadAndForgetsDeadServers(t *testing.T) {
	now := time.Unix(0, 0)
	r := New(time.Second, func() time.Time { return now })
	r.Renew(Server{ID: "a", Region: "eu", Capacity: 10, Load: 5})
	r.Renew(Server{ID: "b", Region: "eu", Capacity: 10, Load: 1})
	r.Renew(Server{ID: "c", Region: "us", Capacity: 10})
	if s, _ := r.Pick("eu"); s.ID != "b" {
		t.Fatal(s.ID)
	}
	now = now.Add(800 * time.Millisecond)
	r.Renew(Server{ID: "a", Region: "eu", Capacity: 10, Load: 5}) // only a and c renew
	r.Renew(Server{ID: "c", Region: "us", Capacity: 10})
	now = now.Add(800 * time.Millisecond)
	if s, _ := r.Pick("eu"); s.ID != "a" {
		t.Fatal("b should have expired, got", s.ID)
	}
}
