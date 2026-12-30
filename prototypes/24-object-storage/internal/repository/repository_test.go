package repository

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"prototypes/24-object-storage/internal/domain"
	"prototypes/24-object-storage/internal/hashring"
)

// Both storage engines must satisfy the same contract.
func TestBlobRepositoryContract(t *testing.T) {
	seg, err := NewSegmentStore(t.TempDir(), 1024)
	if err != nil {
		t.Fatal(err)
	}
	fpb, err := NewFilePerBlob(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string]BlobRepository{"segment": seg, "file-per-blob": fpb} {
		keep := map[string]bool{}
		for i := 0; i < 50; i++ {
			id := fmt.Sprint(i)
			if err := r.Put(id, bytes.Repeat([]byte{byte(i)}, 100)); err != nil {
				t.Fatal(name, err)
			}
			keep[id] = i%10 == 0
		}
		before, _ := r.Usage()
		r.Retain(keep)
		if _, err := r.Compact(0.7); err != nil {
			t.Fatal(name, err)
		}
		if after, _ := r.Usage(); after >= before/2 {
			t.Fatalf("%s: space not reclaimed %d -> %d", name, before, after)
		}
		if got, err := r.Get("40"); err != nil || !bytes.Equal(got, bytes.Repeat([]byte{40}, 100)) {
			t.Fatal(name, "survivor damaged", err)
		}
		if _, err := r.Get("41"); !errors.Is(err, domain.ErrNoBlob) {
			t.Fatal(name, "deleted blob readable", err)
		}
		if err := r.Corrupt("40"); err != nil {
			t.Fatal(name, err)
		}
		if _, err := r.Get("40"); !errors.Is(err, domain.ErrCorrupt) {
			t.Fatal(name, "corruption not detected", err)
		}
	}
}

func TestListingImplementationsAgree(t *testing.T) {
	r := NewShardedObjects(8, hashring.Hash)
	for i := 0; i < 25; i++ {
		r.Replace("b", fmt.Sprintf("a/%02d", i), domain.Version{})
	}
	r.Replace("b", "z", domain.Version{})
	r.Append("b", "a/03", domain.Version{DeleteMarker: true})
	for _, repo := range []ObjectRepository{r, ScatterGather{r}} {
		var all []string
		after := ""
		for {
			keys, next, _ := repo.List("b", "a/", after, 10)
			all = append(all, keys...)
			if next == "" {
				break
			}
			after = next
		}
		if len(all) != 24 || all[0] != "a/00" || all[3] != "a/04" || all[23] != "a/24" {
			t.Fatalf("%T: %v", repo, all)
		}
	}
}
