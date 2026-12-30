// Package domain holds the entities of the chat system. It imports no other layer.
package domain

import "errors"

// Limits from the chapter.
const (
	MaxGroupMembers = 100
	MaxMessageChars = 100_000
)

// Message is one chat message. ID is a LOCAL sequence number: unique and
// increasing inside its channel only, which is all that ordering needs.
type Message struct {
	Channel  string `json:"channel"`
	ID       uint64 `json:"id"`
	From     string `json:"from"`
	Body     string `json:"body"`
	ClientID string `json:"client_id"` // chosen by the sender's device, for retries
}

// Entry is a message in one user's inbox. Seq increases by one per user, so a
// device can say "I have everything up to Seq N" with a single number.
type Entry struct {
	Seq uint64 `json:"seq"`
	Message
}

// Room is a 1:1 or group conversation.
type Room struct {
	ID      string
	Members []string
}

// Frame is the JSON sent over the socket in both directions.
type Frame struct {
	Type     string `json:"type"` // send, ack, heartbeat, logout | message, sent, presence, ready, error
	Channel  string `json:"channel,omitempty"`
	ClientID string `json:"client_id,omitempty"`
	Body     string `json:"body,omitempty"`
	Seq      uint64 `json:"seq,omitempty"`
	Entry    *Entry `json:"entry,omitempty"`
	User     string `json:"user,omitempty"`
	Online   bool   `json:"online,omitempty"`
	Server   string `json:"server,omitempty"`
	Error    string `json:"error,omitempty"`
}

// Errors.
var (
	ErrNotMember = errors.New("not a member of this channel")
	ErrBadRoom   = errors.New("a room needs 2 to 100 members")
	ErrBadBody   = errors.New("message must be 1 to 100000 characters with a client_id")
)
