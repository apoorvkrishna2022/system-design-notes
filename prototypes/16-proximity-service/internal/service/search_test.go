package service

import (
	"testing"

	"prototypes/16-proximity-service/internal/domain"
	"prototypes/16-proximity-service/internal/repository"
)

func TestSyncInvalidatesCacheUnderConcurrentSearch(t *testing.T) {
	repo := repository.NewMemoryBusinesses()
	lbs := NewLBS(repo, repository.NewGeohashIndex(), repository.NewQuadtreeIndex())
	p := domain.Point{Lat: 37.7, Lon: -122.4}
	b := repo.Upsert(domain.Business{Name: "a", Loc: p})
	lbs.Sync()
	if len(lbs.Search(p, 500, 10)) != 1 {
		t.Fatal("not found")
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 200 {
			lbs.Search(p, 500, 10)
			lbs.Nearest(p, 1)
		}
	}()
	b.Loc = domain.Point{Lat: 48.8, Lon: 2.3} // move it
	repo.Upsert(b)
	lbs.Sync()
	<-done
	if n := len(lbs.Search(p, 500, 10)); n != 0 {
		t.Fatal("stale cache", n)
	}
	if len(lbs.Search(b.Loc, 500, 10)) != 1 {
		t.Fatal("missing at new place")
	}
}
