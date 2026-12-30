package repository

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/domain"
)

// One contract test run against every implementation keeps them swappable.
func TestContract(t *testing.T) {
	path := filepath.Join(t.TempDir(), "subs.json")
	file, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	for name, repo := range map[string]Subscriptions{"memory": NewMemory(), "file": file} {
		t.Run(name, func(t *testing.T) {
			if _, err := repo.Get("nope"); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("want ErrNotFound, got %v", err)
			}
			for _, s := range []domain.Subscription{
				{ID: "b", Status: domain.Active, RenewsAt: now},
				{ID: "a", Status: domain.Active, RenewsAt: now.Add(-time.Hour)},
				{ID: "later", Status: domain.Active, RenewsAt: now.Add(time.Hour)},
				{ID: "late", Status: domain.PastDue, RenewsAt: now},
			} {
				if err := repo.Save(s); err != nil {
					t.Fatal(err)
				}
			}
			due, err := repo.DueBy(now)
			if err != nil || len(due) != 2 || due[0].ID != "a" || due[1].ID != "b" {
				t.Fatalf("due = %v, %v", due, err)
			}
		})
	}
	reopened, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.Get("a"); err != nil {
		t.Fatal("file repository lost data:", err)
	}
}
