package service

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"prototypes/24-object-storage/internal/cluster"
	"prototypes/24-object-storage/internal/domain"
	"prototypes/24-object-storage/internal/hashring"
	"prototypes/24-object-storage/internal/repository"
)

func newService(t *testing.T) *Objects {
	t.Helper()
	dir := t.TempDir()
	nodes, err := cluster.New(6, 3, func(id string) (repository.BlobRepository, error) {
		return repository.NewSegmentStore(filepath.Join(dir, id), 64<<10)
	})
	if err != nil {
		t.Fatal(err)
	}
	s := NewObjects(repository.NewBuckets(), repository.NewShardedObjects(8, hashring.Hash),
		repository.NewUploads(), NewDataStore(nodes, repository.NewPlacements()))
	for _, b := range []domain.Bucket{
		{Name: "rep", Policy: domain.Replicated},
		{Name: "ec", Policy: domain.Erasure},
		{Name: "ver", Versioning: true, Policy: domain.Replicated},
	} {
		if err := s.CreateBucket(b); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func blob(n, seed int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7 + seed*13 + i/251)
	}
	return b
}

func TestRackLossAndRepair(t *testing.T) {
	s := newService(t)
	data := blob(10_000, 1)
	for _, b := range []string{"rep", "ec"} {
		if _, err := s.Put(b, "k", "", data); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range s.Data.Nodes {
		if n.Rack == "rack-0" {
			n.SetAlive(false)
		}
	}
	rep := s.Repair()
	if rep.Unavailable != 0 || rep.Rebuilt != rep.Missing {
		t.Fatalf("repair: %+v", rep)
	}
	for _, b := range []string{"rep", "ec"} {
		got, _, st, err := s.Get(b, "k", "")
		if err != nil || !bytes.Equal(got, data) || st.Reconstructed {
			t.Fatalf("%s after repair: %v reconstructed=%v", b, err, st.Reconstructed)
		}
	}
}

func TestCorruptionNeverReachesClient(t *testing.T) {
	s := newService(t)
	data := []byte("precious bytes that must not change")
	v, err := s.Put("rep", "k", "", data)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := s.Data.Locate(v.BlobIDs[0])
	if err := s.Data.Node(info.Chunks[0].Node).Corrupt(info.Chunks[0].ID); err != nil {
		t.Fatal(err)
	}
	got, _, _, err := s.Get("rep", "k", "")
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("got %q, %v", got, err)
	}
	if rep := s.Repair(); rep.Rebuilt != 1 {
		t.Fatalf("scrub: %+v", rep)
	}
}

// A node that returns after repair must have its stale chunks reclaimed.
func TestStaleChunksDroppedAfterRevival(t *testing.T) {
	s := newService(t)
	v, err := s.Put("rep", "k", "", []byte("abc"))
	if err != nil {
		t.Fatal(err)
	}
	info, _ := s.Data.Locate(v.BlobIDs[0])
	dead := s.Data.Node(info.Chunks[0].Node)
	dead.SetAlive(false)
	s.Repair()
	dead.SetAlive(true)
	if _, _, err := s.GC(); err != nil {
		t.Fatal(err)
	}
	if _, err := dead.Get(info.Chunks[0].ID); !errors.Is(err, domain.ErrNoBlob) {
		t.Fatalf("stale chunk still present: %v", err)
	}
}

func TestVersioningAndDeleteMarker(t *testing.T) {
	s := newService(t)
	v1, _ := s.Put("ver", "k", "", []byte("one"))
	s.Put("ver", "k", "", []byte("two"))
	if err := s.Delete("ver", "k", ""); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := s.Get("ver", "k", ""); err != domain.ErrNoKey {
		t.Fatalf("latest after delete: %v", err)
	}
	if keys, _, _ := s.List("ver", "", "", 10); len(keys) != 0 {
		t.Fatalf("deleted key still listed: %v", keys)
	}
	got, _, _, err := s.Get("ver", "k", v1.VersionID)
	if err != nil || string(got) != "one" {
		t.Fatalf("old version: %q %v", got, err)
	}
}

func TestGCKeepsLiveData(t *testing.T) {
	s := newService(t)
	for i := 0; i < 100; i++ {
		s.Put("rep", fmt.Sprint(i), "", blob(2000, i))
	}
	up, _ := s.InitMultipart("ec", "open", "")
	tag, _ := s.UploadPart(up, 1, blob(5000, 500)) // still in progress
	for i := 0; i < 100; i += 2 {
		s.Delete("rep", fmt.Sprint(i), "")
	}
	before, _ := s.Data.Usage()
	swept, _, err := s.GC()
	if err != nil || swept != 50 {
		t.Fatalf("swept %d, %v", swept, err)
	}
	if after, _ := s.Data.Usage(); after >= before {
		t.Fatalf("no space reclaimed: %d -> %d", before, after)
	}
	for i := 1; i < 100; i += 2 {
		got, _, _, err := s.Get("rep", fmt.Sprint(i), "")
		if err != nil || !bytes.Equal(got, blob(2000, i)) {
			t.Fatalf("object %d damaged: %v", i, err)
		}
	}
	if _, err := s.CompleteMultipart(up, []string{tag}); err != nil {
		t.Fatal(err)
	}
	if got, _, _, err := s.Get("ec", "open", ""); err != nil || !bytes.Equal(got, blob(5000, 500)) {
		t.Fatalf("GC destroyed an in-progress upload: %v", err)
	}
}

func TestConcurrentWritesAndGC(t *testing.T) {
	s := newService(t)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 25; i++ {
				key := fmt.Sprintf("%d-%d", w, i)
				if _, err := s.Put("rep", key, "", []byte(key)); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	for i := 0; i < 5; i++ {
		if _, _, err := s.GC(); err != nil {
			t.Error(err)
		}
	}
	wg.Wait()
	for w := 0; w < 4; w++ {
		for i := 0; i < 25; i++ {
			key := fmt.Sprintf("%d-%d", w, i)
			if got, _, _, err := s.Get("rep", key, ""); err != nil || string(got) != key {
				t.Fatalf("%s: %q %v", key, got, err)
			}
		}
	}
}
