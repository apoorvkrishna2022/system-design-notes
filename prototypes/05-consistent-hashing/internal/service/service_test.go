package service

import (
	"strconv"
	"sync"
	"testing"

	"prototypes/05-consistent-hashing/internal/hashring"
	"prototypes/05-consistent-hashing/internal/repository"
	"prototypes/05-consistent-hashing/internal/workload"
)

func TestHotKeyStrategiesFlattenLoad(t *testing.T) {
	var nodes []string
	r := hashring.NewRing(200, nil)
	for i := range 10 {
		nodes = append(nodes, "cache-"+strconv.Itoa(i))
		r.Add(nodes[i], 1)
	}
	reqs := workload.Zipf(workload.Keys(10_000), 100_000, 1.1, 3)
	plain := Simulate(nodes, Plain(r), reqs).Spread.PeakToMean
	rep := Simulate(nodes, ReplicateHot(r, 0.01, 5), reqs).Spread.PeakToMean
	bound := Simulate(nodes, BoundedLoad(r, 1.25, 1000), reqs).Spread.PeakToMean
	if rep >= plain || bound >= plain || bound > 1.3 {
		t.Fatalf("plain %.2f replicate %.2f bounded %.2f", plain, rep, bound)
	}
}

func TestClusterMissThenHitAndConcurrency(t *testing.T) {
	db := repository.NewDatabase()
	c := NewCluster(hashring.NewRing(50, nil), 100, repository.NewLRUCache, db)
	c.AddNode("a", 1)
	if c.Get("k").Hit || !c.Get("k").Hit || db.Reads() != 1 {
		t.Fatal("expected one miss then a hit")
	}
	var wg sync.WaitGroup
	for i := range 60 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch i % 3 {
			case 0:
				c.AddNode("extra", 1)
			case 1:
				c.KillNode("extra")
			default:
				c.Get("k" + strconv.Itoa(i))
				c.Ring()
				c.Stats()
			}
		}()
	}
	wg.Wait()
}
