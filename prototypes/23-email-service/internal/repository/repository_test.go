package repository

import (
	"errors"
	"fmt"
	"testing"

	"prototypes/23-email-service/internal/domain"
)

func TestMailStore(t *testing.T) {
	s, err := OpenMailStore(t.TempDir(), 3)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var ids []string
	for i := range 300 { // enough to flush to SSTables
		e, _, err := s.Add("u", domain.Email{MessageID: fmt.Sprint(i), Folder: domain.Inbox, Subject: fmt.Sprint(i)})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, e.ID)
	}
	if _, dup, _ := s.Add("u", domain.Email{MessageID: "5", Folder: domain.Inbox}); !dup {
		t.Fatal("redelivery must be detected")
	}
	list, _ := s.List("u", domain.Inbox, "")
	if len(list) != 300 || list[0].Subject != "299" {
		t.Fatal("newest first", len(list))
	}
	s.Update("u", ids[0], func(e *domain.Email) { e.Read = true })
	read, _ := s.List("u", domain.Inbox, "read")
	unread, _ := s.List("u", domain.Inbox, "unread")
	if len(read) != 1 || len(unread) != 299 {
		t.Fatal("read/unread tables", len(read), len(unread))
	}
	if other, _ := s.List("v", domain.Inbox, ""); len(other) != 0 {
		t.Fatal("users must be isolated")
	}

	// consistency over availability, then failover without losing data
	_, p := s.PartitionOf("u")
	p.KillLeader()
	if _, _, err := s.Add("u", domain.Email{MessageID: "new", Folder: domain.Inbox}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatal(err)
	}
	if err := p.Failover(); err != nil {
		t.Fatal(err)
	}
	if list, err := s.List("u", domain.Inbox, ""); err != nil || len(list) != 300 {
		t.Fatal(len(list), err)
	}
	if _, err := s.Delete("u", ids[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("u", ids[1]); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("deleted", err)
	}
}

func TestSearchImplementationsAgree(t *testing.T) {
	s, _ := OpenMailStore(t.TempDir(), 2)
	defer s.Close()
	idx, _ := OpenInvertedIndex(t.TempDir())
	defer idx.Close()
	var gone domain.Email
	for i, subj := range []string{"red apple", "green apple", "red car"} {
		e, _, _ := s.Add("u", domain.Email{MessageID: fmt.Sprint(i), Folder: domain.Inbox, Subject: subj, From: "bo@x.test"})
		idx.Index("u", e)
		gone = e
	}
	for _, r := range []SearchRepository{idx, &ScanSearch{Mail: s}} {
		got, err := r.Lookup("u", []string{"red", "from:bo"})
		if err != nil || len(got) != 2 || got[0] != gone.ID {
			t.Fatalf("%T %v %v", r, got, err)
		}
	}
	idx.Remove("u", gone)
	if got, _ := idx.Lookup("u", []string{"red"}); len(got) != 1 {
		t.Fatal("removed email still indexed", got)
	}
}

// A write is acknowledged only when both replicas can take it.
func TestWriteRefusedWithoutFollower(t *testing.T) {
	s, err := OpenMailStore(t.TempDir(), 1)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, p := s.PartitionOf("u")
	p.follower.down = true
	if _, _, err := s.Add("u", domain.Email{MessageID: "m"}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatal(err)
	}
}
