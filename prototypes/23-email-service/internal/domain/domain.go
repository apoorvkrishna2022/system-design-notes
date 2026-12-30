// Package domain holds the entities of the mail service. It imports no other layer.
package domain

import (
	"errors"
	"strings"
)

const (
	Inbox = "inbox"
	Sent  = "sent"
	Junk  = "junk"
	Trash = "trash"
)

var Folders = []string{Inbox, "archive", "drafts", "flagged", Junk, Sent, Trash}

type AttachmentRef struct {
	Name string `json:"filename"`
	Ref  string `json:"ref"` // content hash in the blob store
	Size int    `json:"size"`
}

type Email struct {
	ID          string          `json:"email_id"`
	MessageID   string          `json:"message_id"`
	InReplyTo   string          `json:"in_reply_to,omitempty"`
	References  []string        `json:"references,omitempty"`
	ThreadID    string          `json:"thread_id"`
	From        string          `json:"from"`
	To          []string        `json:"to"`
	Subject     string          `json:"subject"`
	Body        string          `json:"body"`
	Folder      string          `json:"folder"`
	Read        bool            `json:"is_read"`
	Outgoing    bool            `json:"outgoing"` // sent by the mailbox owner
	Attachments []AttachmentRef `json:"attachments,omitempty"`
	Verdict     string          `json:"verdict,omitempty"` // why it went to junk
}

// Summary is what a folder listing shows.
type Summary struct {
	ID      string `json:"email_id"`
	From    string `json:"from"`
	Subject string `json:"subject"`
	Read    bool   `json:"is_read"`
}

type Attachment struct {
	Name string `json:"filename"`
	Data []byte `json:"data"`
}

// Draft is what a user submits to send.
type Draft struct {
	From        string       `json:"from"`
	To          []string     `json:"to"`
	Subject     string       `json:"subject"`
	Body        string       `json:"text"`
	InReplyTo   string       `json:"in_reply_to"`
	Attachments []Attachment `json:"attachments"`
}

// Outbound is a queued delivery. All recipients share one destination domain,
// and attachments are only referenced: the queue stays small.
type Outbound struct {
	From  string   `json:"from"`
	To    []string `json:"to"`
	Email Email    `json:"email"`
}

// Event is pushed to connected clients.
type Event struct {
	Seq     int    `json:"seq"`
	Type    string `json:"type"`
	EmailID string `json:"email_id"`
	Folder  string `json:"folder"`
	From    string `json:"from"`
	Subject string `json:"subject"`
}

var (
	ErrNotFound    = errors.New("not found")
	ErrRejected    = errors.New("message rejected")
	ErrRateLimited = errors.New("rate limited: too many recipients")
	ErrUnavailable = errors.New("mailbox temporarily unavailable (replica down)")
)

// DomainOf returns the part after @.
func DomainOf(addr string) string {
	_, d, _ := strings.Cut(addr, "@")
	return d
}
