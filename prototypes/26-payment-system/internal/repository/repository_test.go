package repository

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"prototypes/26-payment-system/internal/domain"
)

func txn(id string) domain.Txn {
	return domain.Txn{ID: id, Entries: []domain.Entry{{Account: "x", Amount: 5}, {Account: "y", Amount: -5}}}
}

func TestCRC32KnownValue(t *testing.T) {
	if got := crc32([]byte("123456789")); got != 0xCBF43926 { // standard check value
		t.Fatalf("%x", got)
	}
}

func TestJournalSurvivesTornWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "j")
	l, err := OpenFileLedger(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Append(txn("a")); err != nil {
		t.Fatal(err)
	}
	if err := l.Append(txn("a")); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatal(err)
	}
	_ = l.Close()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte{200, 0, 0, 0, 1, 2}) // half a record
	_ = f.Close()
	for i, id := range []string{"b", "c"} { // appends after recovery stay readable
		l, err := OpenFileLedger(path)
		if err != nil || len(l.All()) != i+1 {
			t.Fatal(err)
		}
		if err := l.Append(txn(id)); err != nil {
			t.Fatal(err)
		}
		_ = l.Close()
	}
}

func TestCreateIsAllOrNothing(t *testing.T) {
	r := NewMemoryOrders()
	err := r.Create("c", []domain.Order{{ID: "p"}, {ID: "p"}})
	if !errors.Is(err, domain.ErrDuplicate) || len(r.List()) != 0 {
		t.Fatal(err, r.List())
	}
}
