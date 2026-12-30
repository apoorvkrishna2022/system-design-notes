// Package service holds the chat logic: sending, presence and the per-device
// sync loop. It depends only on repository interfaces.
package service

import (
	"sync/atomic"
	"unicode/utf8"

	"prototypes/12-chat-system/internal/domain"
	"prototypes/12-chat-system/internal/pubsub"
	"prototypes/12-chat-system/internal/repository"
	"prototypes/12-chat-system/internal/sequencer"
)

// Pusher sends a mobile push notification (see the chapter 10 prototype).
type Pusher interface {
	Push(user string, m domain.Message)
}

// Chat is the shared backend of all chat servers.
type Chat struct {
	Messages repository.MessageRepository
	Inbox    repository.InboxRepository
	Cursors  repository.CursorRepository
	Social   repository.SocialRepository
	Pusher   Pusher
	Order    *sequencer.Sequencer
	// Bus carries only hints. The data is in the inbox.
	Bus       *pubsub.Bus[domain.Frame]
	Published atomic.Int64 // presence events published (fan-out cost)
}

func inboxTopic(user string) string    { return "inbox:" + user }
func presenceTopic(user string) string { return "presence:" + user }

// Send stores a message and gets it to everyone in the room:
//
//  1. assign the channel's next id and write it to history;
//  2. copy it into each member's inbox, including the sender's, so the
//     sender's other devices see it;
//  3. nudge any connected device; if a member has none, send a push.
//
// Only after all that does the sender get "sent". If anything crashes earlier,
// the client retries with the same client id and every step is idempotent.
func (c *Chat) Send(from, channel, clientID, body string) (domain.Message, error) {
	room, ok := c.Social.Room(channel)
	member := false
	for _, m := range room.Members {
		member = member || m == from
	}
	if !ok || !member {
		return domain.Message{}, domain.ErrNotMember
	}
	if body == "" || clientID == "" || utf8.RuneCountInString(body) > domain.MaxMessageChars {
		return domain.Message{}, domain.ErrBadBody
	}
	unlock := c.Order.Lock(channel)
	defer unlock()
	msg, duplicate, err := c.Messages.Append(domain.Message{Channel: channel, From: from, ClientID: clientID, Body: body})
	if err != nil {
		return domain.Message{}, err
	}
	for _, user := range room.Members {
		c.Inbox.Add(user, msg)
		online := c.Bus.Publish(inboxTopic(user), domain.Frame{Type: "wake"}) > 0
		if !online && user != from && !duplicate {
			c.Pusher.Push(user, msg)
		}
	}
	return msg, nil
}
