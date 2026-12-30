package service

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"

	"prototypes/24-object-storage/internal/domain"
	"prototypes/24-object-storage/internal/repository"
)

// With too few spare nodes only some shards can be rebuilt. Those must be
// recorded, not thrown away.
func TestPartialRepairIsKept(t *testing.T) {
	s := newService(t)
	data := blob(8_000, 3)
	v, err := s.Put("ec", "k", "", data)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := s.Data.Locate(v.BlobIDs[0])
	holds := map[string]bool{}
	for _, c := range info.Chunks {
		holds[c.Node] = true
	}
	// Lose two shard holders, and all but one of the six spare nodes.
	s.Data.Node(info.Chunks[0].Node).SetAlive(false)
	s.Data.Node(info.Chunks[1].Node).SetAlive(false)
	spares := 0
	for _, n := range s.Data.Nodes {
		if !holds[n.ID] {
			if spares++; spares > 1 {
				n.SetAlive(false)
			}
		}
	}
	if rep := s.Repair(); rep.Missing != 2 || rep.Rebuilt != 1 {
		t.Fatalf("%+v", rep)
	}
	after, _ := s.Data.Locate(v.BlobIDs[0])
	healthy := 0
	for _, c := range after.Chunks {
		if _, err := s.Data.Node(c.Node).Get(c.ID); err == nil {
			healthy++
		}
	}
	if len(after.Chunks) != 12 || healthy != 11 {
		t.Fatalf("%d chunks listed, %d readable, want 12 and 11", len(after.Chunks), healthy)
	}
	if got, _, _, err := s.Get("ec", "k", ""); err != nil || !bytes.Equal(got, data) {
		t.Fatal(err)
	}
}

// overwriteDuringRead overwrites a key and runs GC right after its metadata has
// been looked up, which is the worst moment for a concurrent reader.
type overwriteDuringRead struct {
	repository.ObjectRepository
	hook func()
}

func (o *overwriteDuringRead) Versions(b, k string) []domain.Version {
	vs := o.ObjectRepository.Versions(b, k)
	if h := o.hook; h != nil {
		o.hook = nil
		h()
	}
	return vs
}

func TestGCDoesNotPullDataFromUnderARead(t *testing.T) {
	s := newService(t)
	if _, err := s.Put("rep", "k", "", []byte("old")); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	s.objects = &overwriteDuringRead{s.objects, func() {
		go func() {
			defer close(done)
			s.Put("rep", "k", "", []byte("new"))
			s.GC()
		}()
		select { // GC either finishes now, or waits for this read
		case <-done:
		case <-time.After(200 * time.Millisecond):
		}
	}}
	got, _, _, err := s.Get("rep", "k", "")
	<-done
	if err != nil || string(got) != "old" {
		t.Fatalf("%q %v", got, err)
	}
}

// 6 racks and 12 shards: no rack may hold more than 2, or losing racks costs
// more shards than the code can rebuild.
func TestShardsAreSpreadOverRacks(t *testing.T) {
	s := newService(t)
	for i := range 50 {
		v, err := s.Put("ec", fmt.Sprint(i), "", blob(100, i))
		if err != nil {
			t.Fatal(err)
		}
		info, _ := s.Data.Locate(v.BlobIDs[0])
		racks := map[string]int{}
		for _, c := range info.Chunks {
			if racks[s.Data.Node(c.Node).Rack]++; racks[s.Data.Node(c.Node).Rack] > 2 {
				t.Fatalf("object %d: %v", i, racks)
			}
		}
	}
}

// gcAfterPlacement runs GC once the data is on disk but before the metadata
// that references it is committed.
type gcAfterPlacement struct {
	repository.PlacementRepository
	hook func()
}

func (p *gcAfterPlacement) Save(id string, info repository.BlobInfo) {
	p.PlacementRepository.Save(id, info)
	if h := p.hook; h != nil {
		p.hook = nil
		h()
	}
}

func TestGCDoesNotSweepAnUncommittedPut(t *testing.T) {
	s := newService(t)
	done := make(chan struct{})
	s.Data.placements = &gcAfterPlacement{s.Data.placements, func() {
		go func() {
			defer close(done)
			s.GC()
		}()
		select { // GC either finishes now, or waits for this write
		case <-done:
		case <-time.After(200 * time.Millisecond):
		}
	}}
	if _, err := s.Put("rep", "k", "", []byte("v")); err != nil {
		t.Fatal(err)
	}
	<-done
	if got, _, _, err := s.Get("rep", "k", ""); err != nil || string(got) != "v" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestMultipartRejectsWrongETag(t *testing.T) {
	s := newService(t)
	id, err := s.InitMultipart("rep", "k", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UploadPart(id, 1, []byte("part")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompleteMultipart(id, []string{"wrong"}); !errors.Is(err, domain.ErrInvalidPart) {
		t.Fatal(err)
	}
}
