package main

import (
	"slices"
	"testing"

	"prototypes/design-patterns/creational/registry/internal/storage"
)

func TestDriversRegisteredAndWork(t *testing.T) {
	if !slices.Equal(storage.Drivers(), []string{"file", "memory"}) {
		t.Fatal(storage.Drivers())
	}
	for _, n := range storage.Drivers() {
		s, err := storage.Open(n, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Put("../k", "v"); err != nil {
			t.Fatal(err)
		}
		if v, err := s.Get("../k"); v != "v" || err != nil {
			t.Fatal(v, err)
		}
		if _, err := s.Get("missing"); err == nil {
			t.Fatal("want not found")
		}
	}
}

func TestUnknownAndDuplicate(t *testing.T) {
	if _, err := storage.Open("nope", ""); err == nil {
		t.Fatal("want error")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("want panic")
		}
	}()
	storage.Register("memory", func(string) (storage.Store, error) { return nil, nil })
}
