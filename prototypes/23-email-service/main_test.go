package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/filter"
	"prototypes/23-email-service/internal/websocket"
)

func TestEndToEnd(t *testing.T) {
	w, stop, err := build(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	srv := httptest.NewServer(w.Handler)
	defer srv.Close()
	ws, br, err := websocket.Dial(srv.Listener.Addr().String(), "/v1/ws?user=bob@beta.test")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()

	data := bytes.Repeat([]byte("x.\r\n."), 500)
	body, _ := json.Marshal(domain.Draft{From: "alice@alpha.test", To: []string{"bob@beta.test", "carol@alpha.test", "ghost@beta.test"},
		Subject: "plan", Body: ".dot\nline", Attachments: []domain.Attachment{{Name: "a.bin", Data: data}}})
	resp, err := http.Post(srv.URL+"/v1/messages", "application/json", bytes.NewReader(body))
	if err != nil || resp.StatusCode != 200 {
		t.Fatal(resp.StatusCode, err)
	}
	resp.Body.Close()
	_, push, err := websocket.ReadFrame(br)
	if err != nil || !strings.Contains(string(push), `"plan"`) {
		t.Fatalf("push %s %v", push, err)
	}
	w.Settle()

	bob := w.Beta.Mail
	list, _ := bob.Page("bob@beta.test", domain.Inbox, "", "", 0)
	if len(list) != 1 {
		t.Fatal("bob inbox", list)
	}
	e, _ := bob.Get("bob@beta.test", list[0].ID)
	got, err := bob.Attachment("bob@beta.test", e.ID, 0)
	if err != nil || !bytes.Equal(got, data) || e.Body != ".dot\nline" {
		t.Fatalf("content changed: %q %v", e.Body, err)
	}
	carol, _ := w.Alpha.Mail.Page("carol@alpha.test", domain.Inbox, "", "", 0)
	bounces, _ := w.Alpha.Mail.Page("alice@alpha.test", domain.Inbox, "", "", 0)
	if len(carol) != 1 || len(bounces) != 1 || !strings.HasPrefix(bounces[0].Subject, "Undelivered") {
		t.Fatal("carol", carol, "bounce", bounces)
	}
	if hits, _ := bob.Find("bob@beta.test", "from:alice plan is:unread"); len(hits) != 1 {
		t.Fatal("search", hits)
	}

	// spam goes to junk, malware is refused, floods are limited
	w.Alpha.Mail.Send(domain.Draft{From: "alice@alpha.test", To: []string{"bob@beta.test"}, Subject: "free prize", Body: "claim free money now click"})
	w.Settle()
	if junk, _ := bob.Page("bob@beta.test", domain.Junk, "", "", 0); len(junk) != 1 {
		t.Fatal("junk", junk)
	}
	_, err = w.Alpha.Mail.Send(domain.Draft{From: "alice@alpha.test", To: []string{"bob@beta.test"}, Body: filter.FakeVirus})
	if !errors.Is(err, domain.ErrRejected) {
		t.Fatal(err)
	}
	for range 30 {
		_, err = w.Alpha.Mail.Send(domain.Draft{From: "carol@alpha.test", To: []string{"alice@alpha.test"}, Body: "hi"})
	}
	if !errors.Is(err, domain.ErrRateLimited) {
		t.Fatal(err)
	}

	// delete twice = gone, also from search
	if bob.Delete("bob@beta.test", e.ID) != nil || bob.Delete("bob@beta.test", e.ID) != nil {
		t.Fatal("delete")
	}
	w.Settle()
	if hits, _ := bob.Find("bob@beta.test", "plan"); len(hits) != 0 {
		t.Fatal("still searchable", hits)
	}
}
