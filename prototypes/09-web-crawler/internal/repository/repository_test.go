package repository

import (
	"context"
	"testing"
	"time"

	"prototypes/09-web-crawler/internal/bloom"
	"prototypes/09-web-crawler/internal/domain"
)

func TestMercatorHoldsBackABusyHost(t *testing.T) {
	f := NewMercator(4)
	f.Add(domain.Task{URL: "a1", Host: "a"})
	f.Add(domain.Task{URL: "a2", Host: "a"})
	first, ok := f.Next(context.Background())
	if !ok {
		t.Fatal("no task")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, ok := f.Next(ctx); ok {
		t.Fatal("two requests in flight for one host")
	}
	if len(f.Pending()) != 2 {
		t.Fatal("in-flight task missing from Pending")
	}
	start := time.Now()
	f.Done(first, 30*time.Millisecond)
	if _, ok := f.Next(context.Background()); !ok || time.Since(start) < 30*time.Millisecond {
		t.Fatal("delay not respected")
	}
}

func TestSeenSetsSurviveExport(t *testing.T) {
	for _, pair := range [][2]SeenSet{
		{ExactSeen{}, ExactSeen{}},
		{BloomSeen{bloom.New(100, 0.01)}, BloomSeen{bloom.New(100, 0.01)}},
	} {
		pair[0].Add("u")
		b, err := pair[0].Export()
		if err != nil {
			t.Fatal(err)
		}
		if err := pair[1].Import(b); err != nil || !pair[1].Contains("u") {
			t.Fatal("lost", err)
		}
	}
}
