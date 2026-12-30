package main

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestSemanticMemory(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if r.Saved != 3 || r.Rejected != 1 || !strings.Contains(r.Answer, "Mumbai") {
		t.Fatalf("%+v", r)
	}
	if len(r.History) != 2 || !r.History[0].Superseded || r.History[1].Version != 2 {
		t.Fatalf("history: %+v", r.History)
	}
}

func TestRepositoryIsolatesUsersAndValidates(t *testing.T) {
	repo, err := openFacts(filepath.Join(t.TempDir(), "f.json"))
	if err != nil {
		t.Fatal(err)
	}
	repo.Upsert("a", "city", "Pune")
	repo.Upsert("a", "city", "Pune")
	if len(repo.Current("b")) != 0 || len(repo.History("a", "city")) != 1 {
		t.Fatal("isolation or idempotence")
	}
	for _, v := range []string{"my password is x", "4111111111111111", strings.Repeat("a", 99), ""} {
		if acceptable("city", v) {
			t.Errorf("accepted %q", v)
		}
	}
}
