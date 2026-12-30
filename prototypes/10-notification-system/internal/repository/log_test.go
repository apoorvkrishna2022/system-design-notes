package repository

import (
	"os"
	"path/filepath"
	"testing"

	"prototypes/10-notification-system/internal/domain"
)

func TestLogSkipsTornRecordAndStaysUsable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "n.log")
	l, err := OpenFileLog(path)
	if err != nil {
		t.Fatal(err)
	}
	l.SaveAccepted("e1", []domain.Delivery{{ID: "a"}, {ID: "b"}})
	l.MarkDone("a", domain.Sent)
	l.Close()
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString("deadbeef {\"type")
	f.Close()

	l, _ = OpenFileLog(path)
	r := l.Recover()
	if len(r.Pending) != 1 || r.Pending[0].ID != "b" || r.Corrupt != 1 || !r.Events["e1"] {
		t.Fatalf("%+v", r)
	}
	l.MarkDone("b", domain.Sent) // must not be glued onto the torn line
	l.Close()
	l, _ = OpenFileLog(path)
	defer l.Close()
	if r := l.Recover(); len(r.Pending) != 0 || r.Done != 2 {
		t.Fatalf("%+v", r)
	}
}
