package repository

import (
	"os"
	"path/filepath"
	"prototypes/01-03-scaled-webapp/internal/domain"
	"testing"
	"time"
)

func TestWALStopsAtCorruptTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w")
	good := encodeRecord(domain.Post{LSN: 1, ID: "a", User: "u", Text: "tab\there"})
	os.WriteFile(path, []byte(good+"deadbeef\t2\tb\tu\thalf"), 0o600)
	recs, err := ReadWAL(path)
	if err != nil || len(recs) != 1 || recs[0].ID != "a" {
		t.Fatalf("recs %+v err %v", recs, err)
	}
}

func TestFailoverThenRecoverLosesNothing(t *testing.T) {
	dir := t.TempDir()
	c, err := NewCluster(dir, "t", 2, time.Hour) // replicas never catch up
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	old := c.Primary().Name
	for _, id := range []string{"a", "b", "c"} {
		if _, err := c.Write(domain.Post{ID: id, User: "u"}); err != nil {
			t.Fatal(err)
		}
	}
	if got := c.Read("u", 10, 3); len(got) != 3 {
		t.Fatalf("read-your-writes returned %d posts", len(got))
	}
	_, lost, err := c.Failover()
	if err != nil || lost != 3 {
		t.Fatalf("lost %d err %v", lost, err)
	}
	n, err := c.Recover(filepath.Join(dir, old+".wal"))
	if err != nil || n != 3 || len(c.Primary().Read("u", 10, 0)) != 3 {
		t.Fatalf("recovered %d err %v", n, err)
	}
}
