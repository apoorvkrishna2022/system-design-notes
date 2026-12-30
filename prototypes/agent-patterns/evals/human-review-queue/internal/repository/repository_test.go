package repository

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"prototypes/agent-patterns/evals/human-review-queue/internal/domain"
)

var t0 = time.Unix(0, 0)

func TestPriorityThenAge(t *testing.T) {
	q := NewMemoryQueue(time.Minute)
	for _, x := range []domain.Task{{ID: "low", Priority: 1}, {ID: "old", Priority: 2}, {ID: "new", Priority: 2}} {
		q.Add(x)
	}
	for _, want := range []string{"old", "new", "low"} {
		l, err := q.Lease("a", t0)
		if err != nil || l.Task.ID != want {
			t.Fatal(l.Task.ID, want, err)
		}
	}
}

func TestExpiredLeaseIsFencedOff(t *testing.T) {
	q := NewMemoryQueue(time.Minute)
	q.Add(domain.Task{ID: "x"})
	first, _ := q.Lease("a", t0)
	second, err := q.Lease("b", t0.Add(2*time.Minute))
	if err != nil || second.Task.ID != "x" {
		t.Fatal(err)
	}
	if _, _, err := q.Submit(first.Token, domain.Label{Reviewer: "a"}, t0.Add(2*time.Minute)); !errors.Is(err, domain.ErrStaleLease) {
		t.Fatal("late submit accepted:", err)
	}
	if done, _, err := q.Submit(second.Token, domain.Label{Reviewer: "b"}, t0.Add(2*time.Minute)); err != nil || !done {
		t.Fatal(done, err)
	}
}

func TestDeadLetterAfterRepeatedExpiry(t *testing.T) {
	q := NewMemoryQueue(time.Minute)
	q.Add(domain.Task{ID: "x"})
	now := t0
	for range maxExpiries {
		if _, err := q.Lease("a", now); err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Hour)
	}
	if _, err := q.Lease("a", now); !errors.Is(err, domain.ErrEmpty) {
		t.Fatal(err)
	}
	if _, _, dead := q.Stats(); dead != 1 {
		t.Fatal(dead)
	}
}

func TestSecondLabelNeedsAnotherPerson(t *testing.T) {
	q := NewMemoryQueue(time.Minute)
	q.Add(domain.Task{ID: "x", Needed: 2})
	l, _ := q.Lease("a", t0)
	q.Submit(l.Token, domain.Label{Reviewer: "a"}, t0)
	if _, err := q.Lease("a", t0); !errors.Is(err, domain.ErrEmpty) {
		t.Fatal(err)
	}
	if l, err := q.Lease("b", t0); err != nil {
		t.Fatal(l, err)
	}
}

func TestConcurrentReviewersEachTaskOnce(t *testing.T) {
	q := NewMemoryQueue(time.Minute)
	for range 200 {
		q.Add(domain.Task{})
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	finished := 0
	for _, who := range []string{"a", "b", "c", "d"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				l, err := q.Lease(who, t0)
				if err != nil {
					return
				}
				if done, _, err := q.Submit(l.Token, domain.Label{Reviewer: who}, t0); done && err == nil {
					mu.Lock()
					finished++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	if finished != 200 {
		t.Fatal(finished)
	}
}

func TestGoldenIgnoresTornTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.jsonl")
	g := NewFileGolden(path)
	if err := g.Append(domain.Record{ID: "1"}); err != nil {
		t.Fatal(err)
	}
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"id":"2","def`)
	f.Close()
	got, err := g.All()
	if err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}
}

func TestOnlyTheLeaseHolderCanSubmit(t *testing.T) {
	q := NewMemoryQueue(time.Minute)
	q.Add(domain.Task{ID: "a"})
	l, err := q.Lease("asha", t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := q.Submit(l.Token, domain.Label{Reviewer: "carol"}, t0); !errors.Is(err, domain.ErrStaleLease) {
		t.Fatalf("carol used asha's lease: %v", err)
	}
	if done, _, err := q.Submit(l.Token, domain.Label{Reviewer: "asha"}, t0); err != nil || !done {
		t.Fatal(done, err)
	}
}
