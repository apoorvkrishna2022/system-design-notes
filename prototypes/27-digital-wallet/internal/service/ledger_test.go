package service

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"prototypes/27-digital-wallet/internal/domain"
	"prototypes/27-digital-wallet/internal/repository"
)

func TestReplaySnapshotAndTornTail(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "log")
	snaps := repository.FileSnapshots{Path: filepath.Join(dir, "snap")}
	open := func(s repository.SnapshotRepository) (*Ledger, *repository.FileEventLog, int) {
		events, err := repository.OpenFileEventLog(path)
		if err != nil {
			t.Fatal(err)
		}
		l, n, err := NewLedger(events, s)
		if err != nil {
			t.Fatal(err)
		}
		return l, events, n
	}
	l, f, _ := open(snaps)
	errs, err := l.Execute(domain.Command{TxID: "d", To: "a", Amount: 100},
		domain.Command{TxID: "t", From: "a", To: "b", Amount: 60},
		domain.Command{TxID: "o", From: "a", To: "b", Amount: 60},
		domain.Command{TxID: "t", From: "a", To: "b", Amount: 60})
	if err != nil || errs[2] == nil || errs[3] != nil {
		t.Fatal(errs, err)
	}
	if err := l.Snapshot(); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Execute(domain.Command{TxID: "u", From: "b", To: "a", Amount: 10}); err != nil {
		t.Fatal(err)
	}
	_, want := l.Fingerprint()
	if l.BalanceAt("a", 1) != 100 || l.BalanceAt("a", 2) != 40 {
		t.Fatal("history wrong")
	}
	_ = f.Close()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write([]byte{9, 0, 0, 0, 1})
	_ = file.Close()
	for _, c := range []struct {
		s      repository.SnapshotRepository
		replay int
	}{{snaps, 1}, {repository.NoSnapshots{}, 3}} {
		r, f, n := open(c.s)
		if _, got := r.Fingerprint(); got != want || n != c.replay {
			t.Fatal(got, want, n)
		}
		_ = f.Close()
	}
}

func TestReadModelCatchesUp(t *testing.T) {
	events, err := repository.OpenFileEventLog(filepath.Join(t.TempDir(), "log"))
	if err != nil {
		t.Fatal(err)
	}
	defer events.Close()
	l, _, _ := NewLedger(events, repository.NoSnapshots{})
	if _, err := l.Execute(domain.Command{TxID: "1", To: "a", Amount: 5}); err != nil {
		t.Fatal(err)
	}
	v := NewReadModel(0)
	l.Subscribe(v) // late subscriber gets history
	if _, err := l.Execute(domain.Command{TxID: "2", From: "a", To: "b", Amount: 2}); err != nil {
		t.Fatal(err)
	}
	<-v.Wait("2")
	if bal, seq, st := v.Query("a"); bal != 3 || seq != 2 || len(st) != 2 {
		t.Fatal(bal, seq, st)
	}
	v.Close()
}

// Reusing a transaction id for a different transfer must not report success,
// including after a restart from a snapshot.
func TestReusedTransactionIDRejected(t *testing.T) {
	dir := t.TempDir()
	snaps := repository.FileSnapshots{Path: filepath.Join(dir, "snap")}
	open := func() (*Ledger, *repository.FileEventLog) {
		events, err := repository.OpenFileEventLog(filepath.Join(dir, "log"))
		if err != nil {
			t.Fatal(err)
		}
		l, _, err := NewLedger(events, snaps)
		if err != nil {
			t.Fatal(err)
		}
		return l, events
	}
	l, f := open()
	d := domain.Command{TxID: "d", To: "a", Amount: 100}
	if _, err := l.Execute(d); err != nil {
		t.Fatal(err)
	}
	if err := l.Snapshot(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	l, f = open()
	defer f.Close()
	errs, err := l.Execute(d, domain.Command{TxID: "d", To: "a", Amount: 999})
	if err != nil || errs[0] != nil || !errors.Is(errs[1], domain.ErrReused) {
		t.Fatal(errs, err)
	}
}
