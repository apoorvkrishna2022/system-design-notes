package repository

import (
	"path/filepath"
	"testing"

	"prototypes/12-chat-system/internal/domain"
)

// A message that never reached the disk must not be reported as stored, not
// even when the sender retries it.
func TestRetryAfterFailedWriteIsNotReportedAsStored(t *testing.T) {
	s, err := OpenFileMessages(filepath.Join(t.TempDir(), "m.log"))
	if err != nil {
		t.Fatal(err)
	}
	s.Close() // every write now fails, like a full or broken disk
	m := domain.Message{Channel: "c", From: "a", ClientID: "1", Body: "hi"}
	for range 2 {
		if _, _, err := s.Append(m); err == nil {
			t.Fatal("reported as stored although it is not on disk")
		}
	}
	if h := s.History("c", 0, 10); len(h) != 0 {
		t.Fatal("unsaved message visible in history:", h)
	}
}
