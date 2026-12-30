package transport_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"prototypes/12-chat-system/internal/client"
	"prototypes/12-chat-system/internal/demo"
	"prototypes/12-chat-system/internal/repository"
	"prototypes/12-chat-system/internal/transport"
	"prototypes/12-chat-system/internal/websocket"
)

func cluster(t *testing.T) *demo.Cluster {
	c, err := demo.NewCluster(2, demo.Timing{Heartbeat: 20 * time.Millisecond, Timeout: time.Second, Lease: time.Second},
		repository.NewMemoryMessages(), []byte("k"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c
}

func TestDeliveryAcrossServersAndResume(t *testing.T) {
	c := cluster(t)
	a, b := client.New("ann", "d"), client.New("bob", "d")
	for _, d := range []*client.Device{a, b} {
		if err := c.Connect(d, ""); err != nil {
			t.Fatal(err)
		}
		defer d.Drop()
	}
	if a.Server == b.Server {
		t.Fatal("expected two different servers")
	}
	a.Send("ann-bob", "1", "one")
	if err := b.WaitMessages(1); err != nil {
		t.Fatal(err)
	}
	b.Drop()
	a.Send("ann-bob", "2", "two")
	a.Send("ann-bob", "3", "three")
	if err := c.Connect(b, ""); err != nil {
		t.Fatal(err)
	}
	if err := b.WaitMessages(3); err != nil {
		t.Fatal(err)
	}
	for i, m := range b.Messages() {
		if m.ID != uint64(i+1) {
			t.Fatal("order or duplicate", b.Messages())
		}
	}
}

func TestBadTokenAndForeignOriginRefused(t *testing.T) {
	c := cluster(t)
	s, _ := c.Registry.Pick("eu")
	if _, err := websocket.Dial("ws://" + s.Addr + "/ws?token=ann.forged&device=d"); err == nil {
		t.Fatal("forged token accepted")
	}
	req, _ := http.NewRequest("GET", "http://"+s.Addr+"/ws?device=d&token="+c.Tokens.Issue("ann"), nil)
	req.Header.Set("Origin", "http://evil.example")
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 403 {
		t.Fatal(res, err)
	}
}

func TestHistoryOnlyForMembers(t *testing.T) {
	c := cluster(t)
	h := transport.API(c.Chat, c.Registry, c.Tokens, c.Kill)
	for user, want := range map[string]int{"ann": 200, "cat": 403} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/history?channel=ann-bob&token="+c.Tokens.Issue(user), nil))
		if w.Code != want {
			t.Fatal(user, w.Code)
		}
	}
}
