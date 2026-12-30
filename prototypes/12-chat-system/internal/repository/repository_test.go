package repository

import (
	"os"
	"path/filepath"
	"testing"

	"prototypes/12-chat-system/internal/domain"
)

func TestHistorySurvivesRestartAndTornWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.log")
	s, _ := OpenFileMessages(path)
	s.Append(domain.Message{Channel: "c", From: "a", ClientID: "1", Body: "one"})
	s.Close()
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString(`{"channel":"c","id":2,"bo`)
	f.Close()
	s, _ = OpenFileMessages(path)
	m, dup, _ := s.Append(domain.Message{Channel: "c", From: "a", ClientID: "1", Body: "one"})
	if !dup || m.ID != 1 {
		t.Fatal("retry after restart must not duplicate", m, dup)
	}
	s.Append(domain.Message{Channel: "c", From: "a", ClientID: "2", Body: "two"})
	s.Close()
	s, _ = OpenFileMessages(path)
	defer s.Close()
	if h := s.History("c", 0, 10); len(h) != 2 || h[1].ID != 2 || h[1].Body != "two" {
		t.Fatal(h)
	}
}

func TestInboxIsIdempotentAndCursorNeverMovesBack(t *testing.T) {
	in := NewMemoryInbox()
	m := domain.Message{Channel: "c", ID: 1}
	in.Add("u", m)
	in.Add("u", m)
	if in.LastSeq("u") != 1 || len(in.After("u", 1, 10)) != 0 || len(in.After("u", 0, 10)) != 1 {
		t.Fatal("inbox")
	}
	c := NewMemoryCursors()
	c.Save("u", "d", 5)
	c.Save("u", "d", 3)
	if c.Load("u", "d") != 5 {
		t.Fatal("cursor moved back")
	}
}
