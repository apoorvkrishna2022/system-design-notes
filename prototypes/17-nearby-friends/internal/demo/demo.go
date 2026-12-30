// Package demo wires the system and narrates it over real loopback WebSockets.
package demo

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"time"

	"prototypes/17-nearby-friends/internal/clock"
	"prototypes/17-nearby-friends/internal/domain"
	"prototypes/17-nearby-friends/internal/hashring"
	"prototypes/17-nearby-friends/internal/service"
	"prototypes/17-nearby-friends/internal/transport"
	"prototypes/17-nearby-friends/internal/websocket"
)

// next reads one event from a phone's socket, or reports silence.
func next(c *websocket.Conn, wait time.Duration) (domain.Event, bool) {
	c.SetReadDeadline(time.Now().Add(wait))
	b, err := c.ReadText()
	var ev domain.Event
	return ev, err == nil && json.Unmarshal(b, &ev) == nil
}

func send(c *websocket.Conn, lat, lon float64) {
	b, _ := json.Marshal(domain.Loc{Lat: lat, Lon: lon})
	c.WriteText(b)
}

// Run executes every scenario.
func Run(w io.Writer) error {
	section := func(s string) { fmt.Fprintf(w, "\n=== %s ===\n", s) }
	dir, err := os.MkdirTemp("", "whereabout")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	clk := &clock.Clock{}
	app, err := Build(dir, clk)
	if err != nil {
		return err
	}
	defer app.Close()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: transport.NewHandler(app.Deployment, app.Bus)}
	go srv.Serve(ln)
	defer srv.Close()
	addr := ln.Addr().String()

	section("1. Two phones, two WebSocket servers, one pub/sub channel each")
	app.AddFriend("alice", "bob")
	dial := func(user string, lat, lon float64) (*websocket.Conn, error) {
		return websocket.Dial(addr, fmt.Sprintf("/ws?user=%s&lat=%f&lon=%f", user, lat, lon))
	}
	alice, err := dial("alice", 37.7700, -122.4200)
	if err != nil {
		return err
	}
	defer alice.Close()
	for app.Pick("alice").Lookup("alice") == nil {
		time.Sleep(time.Millisecond)
	}
	bob, err := dial("bob", 37.7800, -122.4100)
	if err != nil {
		return err
	}
	defer bob.Close()
	show := func(who string, c *websocket.Conn) {
		ev, ok := next(c, 300*time.Millisecond)
		switch {
		case !ok:
			fmt.Fprintf(w, "  %-5s hears nothing\n", who)
		case ev.Type == "friend":
			fmt.Fprintf(w, "  %-5s <- %s is %.0f m away\n", who, ev.User, ev.Meters)
		default:
			fmt.Fprintf(w, "  %-5s <- %s %s\n", who, ev.Type, ev.User)
		}
	}
	fmt.Fprintf(w, "alice on %s, bob on %s; bob's channel lives on %s\n",
		app.Pick("alice").Name, app.Pick("bob").Name, app.Bus.Node(service.UserChannel("bob")).Name)
	show("alice", alice) // bob's first update, pushed
	show("bob", bob)     // alice from the location cache at connect
	send(bob, 37.7750, -122.4180)
	show("alice", alice)

	section("2. Distance filter: the server forwards only friends within 5 miles")
	fmt.Fprintln(w, "bob drives far away, then further, then comes back:")
	send(bob, 37.90, -122.30)
	show("alice", alice)
	send(bob, 37.95, -122.30)
	show("alice", alice)
	send(bob, 37.7750, -122.4180)
	show("alice", alice)

	section("3. A pub/sub node dies (failure, then repair by service discovery)")
	node := app.Bus.Node(service.UserChannel("bob"))
	node.SetUp(false)
	send(bob, 37.7760, -122.4180)
	fmt.Fprintf(w, "%s crashed; bob sends an update before anyone notices:\n", node.Name)
	show("alice", alice)
	clk.Advance(4 * time.Second)
	app.Bus.Heartbeat()
	_, _, _, _, re := app.Servers[0].Stats()
	_, _, _, _, re2 := app.Servers[1].Stats()
	fmt.Fprintf(w, "lease expired: ring rebuilt, %d subscriptions moved; bob's channel now on %s\n",
		re+re2, app.Bus.Node(service.UserChannel("bob")).Name)
	send(bob, 37.7765, -122.4180)
	show("alice", alice)

	section("4. Friend changes, strangers nearby, and draining a server")
	carol, err := dial("carol", 37.7712, -122.4200)
	if err != nil {
		return err
	}
	defer carol.Close()
	for app.Pick("carol").Lookup("carol") == nil {
		time.Sleep(time.Millisecond)
	}
	app.AddFriend("alice", "carol")
	fmt.Fprintln(w, "alice adds carol as a friend (her server subscribes to carol's channel):")
	show("alice", alice)
	for _, u := range []string{"erin", "frank"} {
		app.Pick(u).Connect(u, domain.Loc{Lat: 37.7700, Lon: -122.4200}, true)
	}
	app.Pick("erin").Update("erin", domain.Loc{Lat: 37.7701, Lon: -122.4200})
	for {
		ev, ok := app.Pick("frank").Lookup("frank").Out.Pop()
		if !ok || ev.Type == "stranger" {
			fmt.Fprintf(w, "opt-in geohash channels: frank sees stranger %s, %.0f m away\n", ev.User, ev.Meters)
			break
		}
	}
	draining := app.Pick("alice")
	n := draining.Drain()
	fmt.Fprintf(w, "draining %s for a deploy: %d client(s) told to reconnect\n", draining.Name, n)
	alice.Close()
	if alice, err = dial("alice", 37.7700, -122.4200); err != nil {
		return err
	}
	defer alice.Close()
	for app.Pick("alice").Lookup("alice") == nil {
		time.Sleep(time.Millisecond)
	}
	fmt.Fprintf(w, "alice reconnects to %s and is re-seeded from the location cache:\n", app.Pick("alice").Name)
	show("alice", alice)
	show("alice", alice)
	draining.Undrain()

	section("5. Why consistent hashing: channels that move when one node is added")
	old := []string{"n1", "n2", "n3", "n4", "n5", "n6", "n7", "n8", "n9", "n10"}
	before, after := hashring.New(old), hashring.New(append(old, "n11"))
	ringMoved, modMoved, total := 0, 0, 20000
	for i := range total {
		k := service.UserChannel(fmt.Sprint(i))
		if before.Owner(k) != after.Owner(k) {
			ringMoved++
		}
		if hashring.Modulo(k, 10) != hashring.Modulo(k, 11) {
			modMoved++
		}
	}
	fmt.Fprintf(w, "  hash %% N:          %5.1f%% of %d channels resubscribe\n", 100*float64(modMoved)/float64(total), total)
	fmt.Fprintf(w, "  consistent hashing: %5.1f%% (ideal 1/11 = %.1f%%)\n", 100*float64(ringMoved)/float64(total), 100.0/11)

	section("6. TTL: users who stop reporting disappear")
	fmt.Fprintf(w, "cache holds %d locations", app.Cache.Len())
	clk.Advance(11 * time.Minute)
	fmt.Fprintf(w, "; 11 minutes of silence later it holds %d (history file keeps %s)\n", app.Cache.Len(), rows(app, "bob"))

	section("7. Fan-out under load (simulated users walking around one city)")
	simulate(w, app, 600, 40, 6)

	section("8. Capacity arithmetic with the chapter's assumptions")
	concurrent, interval, friends, online := 10_000_000.0, 30.0, 400.0, 0.10
	in := concurrent / interval
	fmt.Fprintf(w, "%.0f updates/s in x %.0f online friends = %.1fM pushes/s -> ~%.0f pub/sub servers at 100k pushes/s\n",
		in, friends*online, in*friends*online/1e6, in*friends*online/100_000)
	return nil
}

func rows(a *App, user string) string {
	h, _ := a.History.For(user)
	return fmt.Sprintf("%d rows for %s", len(h), user)
}

// simulate connects users in-process (no sockets) and moves them around.
func simulate(w io.Writer, app *App, users, friends, rounds int) {
	r := rand.New(rand.NewPCG(5, 6))
	at := func() domain.Loc {
		return domain.Loc{Lat: 37.77 + r.NormFloat64()*0.08, Lon: -122.42 + r.NormFloat64()*0.08}
	}
	name := func(i int) string { return fmt.Sprintf("u%d", i) }
	for i := range users {
		for range friends / 2 {
			app.Friends.Add(name(i), name(r.IntN(users)))
		}
	}
	sum := func() (delivered, forwarded, filtered int) {
		for _, n := range app.Bus.Names() {
			_, _, d, _, _ := app.Bus.Get(n).Stats()
			delivered += d
		}
		for _, s := range app.Servers {
			_, _, f, x, _ := s.Stats()
			forwarded, filtered = forwarded+f, filtered+x
		}
		return
	}
	for i := range users {
		app.Pick(name(i)).Connect(name(i), at(), false)
	}
	time.Sleep(100 * time.Millisecond)
	d0, f0, x0 := sum()
	start := time.Now()
	for range rounds {
		for i := range users {
			app.Pick(name(i)).Update(name(i), at())
		}
	}
	elapsed := time.Since(start)
	time.Sleep(200 * time.Millisecond) // let the inbox queues drain
	d1, f1, x1 := sum()
	n := users * rounds
	fmt.Fprintf(w, "%d updates published in %v\n", n, elapsed.Round(time.Millisecond))
	fmt.Fprintf(w, "pub/sub delivered %d messages to the 2 servers (one per server, not one per friend)\nthe servers then forwarded %d events to phones and filtered %d as too far\n", d1-d0, f1-f0, x1-x0)
	dropped := 0
	for i := range users {
		if s := app.Pick(name(i)).Lookup(name(i)); s != nil {
			dropped += s.Out.DroppedCount()
		}
	}
	fmt.Fprintf(w, "these phones never read, so their bounded queues dropped %d old events instead of blocking anyone\n", dropped)
}
