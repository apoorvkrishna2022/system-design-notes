package repository

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"prototypes/28-stock-exchange/internal/domain"
)

func TestMmapLogStopsAtCorruptRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	l, err := OpenMmapLog(path, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		if err := l.Append(domain.Command{Seq: uint64(i), User: "u", Symbol: "ACME", Price: int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Append(domain.Command{Seq: 4}); !errors.Is(err, domain.ErrLogFull) {
		t.Fatal(err)
	}
	if got := l.From(2); len(got) != 2 || got[0].Price != 2 || got[0].User != "u" || got[0].Symbol != "ACME" {
		t.Fatal(got)
	}
	_ = l.Close()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b[2*recordSize+30] ^= 1 // damage the third record
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	l, err = OpenMmapLog(path, 3)
	if err != nil || len(l.From(1)) != 2 {
		t.Fatal(err)
	}
	_ = l.Close()
}
