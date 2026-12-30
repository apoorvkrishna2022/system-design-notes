package repository

import (
	"testing"
	"time"

	"prototypes/01-03-scaled-webapp/internal/domain"
)

func TestFailoverPromotesTheMostCaughtUpReplica(t *testing.T) {
	c, err := NewCluster(t.TempDir(), "f", 2, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	// Stall the first replica so that only the second one receives the write.
	behind, ahead := c.replicas[0], c.replicas[1]
	close(c.stop[behind])
	delete(c.stop, behind)
	time.Sleep(20 * time.Millisecond)
	lsn, err := c.Write(domain.Post{ID: "1", User: "u", Text: "x"})
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); ahead.LSN() < lsn; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("replica never caught up")
		}
	}
	name, lost, err := c.Failover()
	if err != nil || name != ahead.Name || lost != 0 {
		t.Fatalf("promoted %s, lost %d, err %v; want %s with nothing lost", name, lost, err, ahead.Name)
	}
}
