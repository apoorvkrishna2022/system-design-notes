package repository

import (
	"testing"

	"prototypes/08-url-shortener/internal/domain"
)

// With a primary down, the code list (used to rebuild the bloom filter) must
// come from the replica, like every other read.
func TestCodesReadsReplicaWhenPrimaryDown(t *testing.T) {
	s, err := OpenShardedStore(t.TempDir(), 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Insert(domain.Link{Code: "abc", LongURL: "https://example.com"}); err != nil {
		t.Fatal(err)
	}
	s.SetPrimaryDown(0, true)
	clear(s.shards[0].primary) // a dead primary's memory is unreachable
	if got := s.Codes(); len(got) != 1 || got[0] != "abc" {
		t.Fatalf("codes %v", got)
	}
}
