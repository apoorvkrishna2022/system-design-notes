package main

import (
	"fmt"
	"strings"
	"testing"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/smtp"
)

// Mail that is accepted for sending must reach the other domain's inbox intact.
func TestCrossDomainMailReachesInbox(t *testing.T) {
	for name, d := range map[string]domain.Draft{
		"semicolon in file name": {Body: "see attached", Attachments: []domain.Attachment{{Name: "a;b.txt", Data: []byte("x")}}},
		"70 KB paragraph":        {Body: strings.Repeat("word ", 14_000)},
	} {
		t.Run(name, func(t *testing.T) {
			w, stop, err := build(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			d.From, d.To = "alice@alpha.test", []string{"bob@beta.test"}
			if _, err := w.Alpha.Mail.Send(d); err != nil {
				t.Fatal(err)
			}
			w.Settle()
			got, _ := w.Beta.Mail.Page("bob@beta.test", domain.Inbox, "", "", 0)
			if len(got) != 1 {
				junk, _ := w.Beta.Mail.Page("bob@beta.test", domain.Junk, "", "", 0)
				t.Fatalf("inbox=%d junk=%d", len(got), len(junk))
			}
		})
	}
}

// Every recipient count the validation allows must be sendable.
func TestMaximumRecipientsCanBeSent(t *testing.T) {
	w, stop, err := build(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	var to []string
	for i := range 21 {
		to = append(to, fmt.Sprintf("u%d@beta.test", i))
	}
	_, err = w.Alpha.Mail.Send(domain.Draft{From: "alice@alpha.test", To: to, Body: "hi"})
	w.Settle()
	if err != nil && strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("a first send within the documented limits was refused: %v", err)
	}
}

type refusingSender struct{ code int }

func (s refusingSender) Send(string, string, []string, []byte) (map[string]error, error) {
	return nil, &smtp.Error{Code: s.code, Msg: "refused"}
}

// Deliver returns an error only when the queue should try again.
func TestOnlyTemporaryFailuresAreRetried(t *testing.T) {
	w, stop, err := build(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	job := domain.Outbound{From: "alice@alpha.test", To: []string{"bob@beta.test"},
		Email: domain.Email{MessageID: "<m@alpha.test>", From: "alice@alpha.test"}}
	for code, retry := range map[int]bool{451: true, 554: false} {
		w.Alpha.Mail.SMTP = refusingSender{code}
		if err := w.Alpha.Mail.Deliver(job, 1); (err != nil) != retry {
			t.Errorf("%d: err=%v, want retry=%v", code, err, retry)
		}
	}
}
