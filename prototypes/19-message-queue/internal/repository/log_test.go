package repository

import (
	"fmt"
	"os"
	"testing"

	"prototypes/19-message-queue/internal/domain"
)

func fill(t *testing.T, l PartitionLog, n int) {
	t.Helper()
	for i := range n {
		if err := l.Append([]domain.Record{{Offset: uint64(i), Key: "k", Value: fmt.Appendf(nil, "v%d", i)}}); err != nil {
			t.Fatal(err)
		}
	}
}

// Both implementations must behave the same for the broker.
func TestPartitionLogContract(t *testing.T) {
	file, err := OpenFileLog(t.TempDir(), 200, false)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for name, l := range map[string]PartitionLog{"file": file, "memory": &MemoryLog{}} {
		fill(t, l, 100)
		recs, err := l.Read(37, 30)
		if err != nil || len(recs) != 30 || string(recs[0].Value) != "v37" || string(recs[29].Value) != "v66" {
			t.Fatalf("%s: read: %d %v", name, len(recs), err)
		}
		if err := l.TruncateTo(50); err != nil || l.EndOffset() != 50 {
			t.Fatalf("%s: truncate: %d %v", name, l.EndOffset(), err)
		}
		if l.ApplyRetention(100) == 0 || l.StartOffset() == 0 || l.EndOffset() != 50 {
			t.Fatalf("%s: retention: start=%d end=%d", name, l.StartOffset(), l.EndOffset())
		}
		if recs, _ := l.Read(0, 1); len(recs) != 1 || recs[0].Offset != l.StartOffset() {
			t.Fatalf("%s: read below start", name)
		}
	}
}

func TestReopenAndCorruption(t *testing.T) {
	dir := t.TempDir()
	l, err := OpenFileLog(dir, 200, false)
	if err != nil {
		t.Fatal(err)
	}
	fill(t, l, 50)
	if l.Segments() < 5 {
		t.Fatalf("expected many segments, got %d", l.Segments())
	}
	// Flip one bit in the last record: recovery must drop it.
	name, size := l.ActiveFile(), l.active().size
	l.Close()
	b, _ := os.ReadFile(name)
	b[size-1] ^= 1
	os.WriteFile(name, b, 0o644)
	l, err = OpenFileLog(dir, 200, false)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if l.EndOffset() != 49 || l.Recovered() == 0 {
		t.Fatalf("end=%d recovered=%d", l.EndOffset(), l.Recovered())
	}
}
