package service

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"prototypes/12-chat-system/internal/domain"
	"prototypes/12-chat-system/internal/pubsub"
	"prototypes/12-chat-system/internal/repository"
	"prototypes/12-chat-system/internal/sequencer"
)

type pushes struct {
	mu    sync.Mutex
	users []string
}

func (p *pushes) Push(u string, _ domain.Message) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.users = append(p.users, u)
}

func newChat(t *testing.T, members ...string) (*Chat, *pushes) {
	p := &pushes{}
	social := repository.NewMemorySocial()
	if err := social.CreateRoom(domain.Room{ID: "r", Members: members}); err != nil {
		t.Fatal(err)
	}
	return &Chat{Messages: repository.NewMemoryMessages(), Inbox: repository.NewMemoryInbox(),
		Cursors: repository.NewMemoryCursors(), Social: social, Pusher: p,
		Order: &sequencer.Sequencer{}, Bus: pubsub.New[domain.Frame]()}, p
}

func TestConcurrentSendersGiveEveryoneTheSameOrder(t *testing.T) {
	c, _ := newChat(t, "a", "b", "c")
	var wg sync.WaitGroup
	for i := range 200 {
		wg.Go(func() { c.Send([]string{"a", "b"}[i%2], "r", fmt.Sprint(i), "x") })
	}
	wg.Wait()
	for _, u := range []string{"a", "b", "c"} {
		var ids []uint64
		for _, e := range c.Inbox.After(u, 0, 1000) {
			ids = append(ids, e.ID)
		}
		if len(ids) != 200 || !slices.IsSorted(ids) {
			t.Fatal(u, len(ids), slices.IsSorted(ids))
		}
	}
}

func TestRetriedSendIsStoredOnceAndOfflinePushedOnce(t *testing.T) {
	c, p := newChat(t, "a", "b")
	c.Send("a", "r", "1", "hi")
	c.Send("a", "r", "1", "hi")
	if c.Inbox.LastSeq("b") != 1 || !slices.Equal(p.users, []string{"b"}) {
		t.Fatal(c.Inbox.LastSeq("b"), p.users)
	}
}

func TestMembershipAndLimits(t *testing.T) {
	c, _ := newChat(t, "a", "b")
	if _, err := c.Send("eve", "r", "1", "x"); !errors.Is(err, domain.ErrNotMember) {
		t.Fatal(err)
	}
	if _, err := c.Send("a", "r", "1", ""); !errors.Is(err, domain.ErrBadBody) {
		t.Fatal(err)
	}
	big := make([]string, 101)
	for i := range big {
		big[i] = fmt.Sprint(i)
	}
	if err := c.Social.CreateRoom(domain.Room{ID: "big", Members: big}); !errors.Is(err, domain.ErrBadRoom) {
		t.Fatal(err)
	}
}

func TestPresenceTimeoutAndNoFlicker(t *testing.T) {
	c, _ := newChat(t, "a", "b")
	now := time.Unix(0, 0)
	p := NewPresence(c, 30*time.Second, func() time.Time { return now })
	p.Beat("a")
	now = now.Add(20 * time.Second) // short disconnect
	p.Sweep()
	p.Beat("a")
	if !p.Online("a") || c.Published.Load() != 1 {
		t.Fatal("flickered", c.Published.Load())
	}
	now = now.Add(31 * time.Second)
	p.Sweep()
	if p.Online("a") || c.Published.Load() != 2 {
		t.Fatal("should be offline")
	}
}
