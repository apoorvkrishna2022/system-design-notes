package demo

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"prototypes/12-chat-system/internal/client"
	"prototypes/12-chat-system/internal/domain"
	"prototypes/12-chat-system/internal/repository"
)

func bodies(es []domain.Entry) string {
	var out []string
	for _, e := range es {
		out = append(out, e.From+":"+e.Body)
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// Run plays every scenario over real WebSocket connections on localhost.
func Run(out io.Writer) error {
	say := func(format string, args ...any) { fmt.Fprintf(out, format+"\n", args...) }
	step := func(title string) { say("\n=== %s ===", title) }
	dir, err := os.MkdirTemp("", "chat-demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	history, err := repository.OpenFileMessages(filepath.Join(dir, "messages.log"))
	if err != nil {
		return err
	}
	defer history.Close()
	timing := Timing{Heartbeat: 50 * time.Millisecond, Timeout: 300 * time.Millisecond, Lease: 200 * time.Millisecond}
	c, err := NewCluster(3, timing, history, []byte("demo-key"))
	if err != nil {
		return err
	}
	defer c.Close()

	step("1. Service discovery spreads devices over chat servers")
	ann, bob := client.New("ann", "phone"), client.New("bob", "phone")
	laptop := client.New("ann", "laptop")
	for _, d := range []*client.Device{ann, bob, laptop} {
		if err := c.Connect(d, ""); err != nil {
			return err
		}
		defer d.Drop()
		say("  %s's %-6s -> %s", d.User, d.Name, d.Server)
	}

	step("2. One-on-one, across servers, with a retried send")
	begin := time.Now()
	id, err := ann.Send("ann-bob", "m1", "hi bob")
	if err != nil {
		return err
	}
	if err := bob.WaitMessages(1); err != nil {
		return err
	}
	say("  stored as message #%d and received by bob in %v", id, time.Since(begin).Round(100*time.Microsecond))
	again, err := ann.Send("ann-bob", "m1", "hi bob") // as if the "sent" reply was lost
	if err != nil {
		return err
	}
	say("  ann retries with the same client id -> message #%d again; bob has %d message(s)", again, len(bob.Messages()))
	if err := laptop.WaitMessages(1); err != nil {
		return err
	}
	say("  ann's laptop also received it: %s", bodies(laptop.Messages()))

	step("3. Multiple devices: each has its own cursor")
	laptop.Drop()
	ann.Send("ann-bob", "m2", "lunch?")
	bob.Send("ann-bob", "m3", "yes")
	if err := ann.WaitMessages(3); err != nil {
		return err
	}
	say("  laptop offline at cursor %d, phone at cursor %d", laptop.Cursor, ann.Cursor)
	asked := laptop.Cursor
	if err := c.Connect(laptop, ""); err != nil {
		return err
	}
	if err := laptop.WaitMessages(3); err != nil {
		return err
	}
	say("  laptop reconnects asking for 'after %d' and gets the rest: cursor now %d", asked, laptop.Cursor)

	step("4. Group chat and an offline member")
	before := c.Inbox.Writes()
	if _, err := ann.Send("team", "g1", "standup in 5"); err != nil {
		return err
	}
	say("  1 message to a group of 3 = %d inbox writes (a group of 100 would be 100)", c.Inbox.Writes()-before)
	say("  cat has no connection: %v", c.Pushes.Lines())
	cat := client.New("cat", "phone")
	if err := c.Connect(cat, ""); err != nil {
		return err
	}
	defer cat.Drop()
	if err := cat.WaitMessages(1); err != nil {
		return err
	}
	say("  cat opens the app and syncs: %s", bodies(cat.Messages()))

	step("5. Two people type at once: one order for everybody")
	var wg sync.WaitGroup
	for _, d := range []*client.Device{ann, bob} {
		wg.Go(func() {
			for i := range 20 {
				d.Send("team", fmt.Sprintf("%s-%d", d.User, i), "x")
			}
		})
	}
	wg.Wait()
	ids := func(d *client.Device) (out []uint64) {
		for _, e := range d.Messages() {
			if e.Channel == "team" {
				out = append(out, e.ID)
			}
		}
		return
	}
	if err := cat.WaitMessages(41); err != nil {
		return err
	}
	if err := bob.WaitMessages(44); err != nil {
		return err
	}
	say("  cat sees 41 team messages in id order: %v; bob sees the same ids: %v",
		slices.IsSorted(ids(cat)), slices.Equal(ids(cat), ids(bob)))

	step("6. A chat server crashes")
	dead := bob.Server
	lost := client.New("bob", "tablet") // a device that does NOT synchronise
	for _, d := range []*client.Device{bob, lost} {
		d.Drop()
		if err := d.Connect("ws://"+serverAddr(c, dead)+"/ws", c.Tokens.Issue("bob"), timing.Heartbeat, "latest"); err != nil {
			return err
		}
	}
	bobHad := len(bob.Messages())
	c.Kill(dead)
	say("  %s (bob's) is killed; no goodbye is sent", dead)
	if err := c.senderReconnect(ann); err != nil { // ann may have been on it too
		return err
	}
	for i := range 3 {
		if _, err := ann.Send("ann-bob", fmt.Sprintf("down-%d", i), fmt.Sprintf("msg %d while you were gone", i+1)); err != nil {
			return err
		}
	}
	var alive []string
	for _, s := range c.Registry.Alive() {
		alive = append(alive, s.ID)
	}
	say("  after the lease expires discovery offers only %v", alive)
	if err := c.Connect(bob, ""); err != nil {
		return err
	}
	if err := c.Connect(lost, "latest"); err != nil {
		return err
	}
	defer lost.Drop()
	if err := bob.WaitMessages(bobHad + 3); err != nil {
		return err
	}
	say("  bob's phone (resumes from cursor, now on %s): recovered %d of 3", bob.Server, len(bob.Messages())-bobHad)
	say("  bob's tablet (asks only for new messages):     recovered %d of 3", len(lost.Messages()))

	step("7. Online presence from heartbeats")
	lost.Drop()
	cat.Drop()
	time.Sleep(timing.Timeout + 150*time.Millisecond)
	say("  cat's app vanished silently; after %v without a heartbeat, online = %v", timing.Timeout, c.Presence.Online("cat"))
	published := c.Chat.Published.Load()
	for range 3 { // a train going through tunnels
		bob.Drop()
		time.Sleep(timing.Timeout / 4)
		if err := c.Connect(bob, ""); err != nil {
			return err
		}
	}
	say("  bob drops and reconnects 3 times quickly: %d presence events published to friends", c.Chat.Published.Load()-published)
	bob.Drop()
	time.Sleep(timing.Timeout + 150*time.Millisecond)
	seen := ann.Presence()
	if len(seen) > 0 {
		last := seen[len(seen)-1]
		say("  then bob really goes: ann's phone is told %s online=%v", last.User, last.Online)
	}

	step("History is permanent")
	reopened, err := repository.OpenFileMessages(filepath.Join(dir, "messages.log"))
	if err != nil {
		return err
	}
	defer reopened.Close()
	say("  reading the log file again: %d team messages, last id %d",
		len(reopened.History("team", 0, 1000)), reopened.History("team", 0, 1)[0].ID)
	return nil
}

func serverAddr(c *Cluster, id string) string {
	for _, s := range c.Registry.Alive() {
		if s.ID == id {
			return s.Addr
		}
	}
	return ""
}

// senderReconnect reconnects d once a dead server's lease has gone.
func (c *Cluster) senderReconnect(d *client.Device) error {
	d.Drop()
	time.Sleep(c.Timing.Lease + 50*time.Millisecond) // wait for the dead lease to go
	return c.Connect(d, "")
}
