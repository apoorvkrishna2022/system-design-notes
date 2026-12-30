package main

import (
	"errors"
	"sync"
	"testing"
)

func TestSaveRules(t *testing.T) {
	tab := NewTable()
	a := tab.New("a@x.io")
	if err := a.Save(); err != nil {
		t.Fatal(err)
	}
	if err := a.Save(); err != nil {
		t.Fatal("re-saving itself must work:", err)
	}
	if err := tab.New("A@X.io ").Save(); !errors.Is(err, ErrTaken) {
		t.Fatal(err)
	}
	if err := tab.New("x").Save(); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	a.Delete()
	if _, err := tab.Find(a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

func TestRecordFailureConcurrent(t *testing.T) {
	tab := NewTable()
	a := tab.New("a@x.io")
	a.Save()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			c, _ := tab.Find(a.ID)
			c.RecordFailure()
		})
	}
	wg.Wait()
	if c, _ := tab.Find(a.ID); c.Failures != 50 {
		t.Fatal(c.Failures)
	}
}
