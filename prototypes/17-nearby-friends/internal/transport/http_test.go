package transport_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"prototypes/17-nearby-friends/internal/clock"
	"prototypes/17-nearby-friends/internal/demo"
	"prototypes/17-nearby-friends/internal/domain"
	"prototypes/17-nearby-friends/internal/service"
	"prototypes/17-nearby-friends/internal/transport"
	"prototypes/17-nearby-friends/internal/websocket"
)

func expect(t *testing.T, c *websocket.Conn, typ, user string) {
	t.Helper()
	c.SetReadDeadline(time.Now().Add(time.Second))
	b, err := c.ReadText()
	var ev domain.Event
	if err != nil || json.Unmarshal(b, &ev) != nil || ev.Type != typ || ev.User != user {
		t.Fatalf("want %s %s, got %+v err=%v", typ, user, ev, err)
	}
}

func TestPushDistanceFilterAndNodeFailure(t *testing.T) {
	clk := &clock.Clock{}
	app, err := demo.Build(t.TempDir(), clk)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(transport.NewHandler(app.Deployment, app.Bus))
	t.Cleanup(func() { srv.Close(); app.Close() })
	addr := strings.TrimPrefix(srv.URL, "http://")
	app.AddFriend("a", "b")
	a, err := websocket.Dial(addr, "/ws?user=a&lat=37.77&lon=-122.42")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	for app.Pick("a").Lookup("a") == nil {
		time.Sleep(time.Millisecond)
	}
	b, err := websocket.Dial(addr, "/ws?user=b&lat=37.78&lon=-122.42")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	expect(t, a, "friend", "b")
	b.Ping([]byte("hi"))
	// over 125 bytes uses the extended length field of the frame header
	b.WriteText([]byte(`{"lat":39,"lon":-122.42,"pad":"` + strings.Repeat("x", 300) + `"}`))
	expect(t, a, "friend_gone", "b")

	node := app.Bus.Node(service.UserChannel("b"))
	node.SetUp(false)
	clk.Advance(5 * time.Second)
	app.Bus.Heartbeat()
	if app.Bus.Node(service.UserChannel("b")) == node {
		t.Fatal("dead node still owns the channel")
	}
	b.WriteText([]byte(`{"lat":37.775,"lon":-122.42}`))
	expect(t, a, "friend", "b")
}
