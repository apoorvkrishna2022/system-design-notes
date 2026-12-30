// Package domain holds the shared vocabulary of the system. It imports no
// other layer. Read this file first.
package domain

import (
	"errors"
	"time"
)

// Channel is one way of reaching a user. Each channel gets its own queue and
// workers, so a slow or dead provider only hurts its own channel.
type Channel string

const (
	IOSPush     Channel = "ios_push"
	AndroidPush Channel = "android_push"
	SMS         Channel = "sms"
	Email       Channel = "email"
)

// AllChannels lists every supported channel.
var AllChannels = []Channel{IOSPush, AndroidPush, SMS, Email}

// Request is what a trigger service (billing, shipping, a cron job) sends.
type Request struct {
	EventID  string            `json:"event_id"` // chosen by the caller; the dedup key
	UserID   string            `json:"user_id"`
	Template string            `json:"template"`
	Data     map[string]string `json:"data"`
}

// Delivery is one message to one destination. A single Request fans out to
// several Deliveries (two phones + one email = three).
type Delivery struct {
	ID       string  `json:"id"` // event id / channel / destination
	EventID  string  `json:"event_id"`
	UserID   string  `json:"user_id"`
	Channel  Channel `json:"channel"`
	To       string  `json:"to"` // device token, phone number or email address
	Title    string  `json:"title"`
	Body     string  `json:"body"`
	Attempts int     `json:"attempts"`
}

// Status is the life cycle of a Delivery.
type Status string

const (
	Pending Status = "pending" // logged, not yet confirmed by the provider
	Sent    Status = "sent"    // the provider accepted it
	Dead    Status = "dead"    // gave up; parked in the dead-letter queue
)

// DeadLetter is a message we gave up on, kept for a human (or a replay tool).
type DeadLetter struct {
	Delivery Delivery `json:"delivery"`
	Reason   string   `json:"reason"`
}

// Device is one installed app that can receive push messages.
type Device struct {
	Token    string  `json:"token"`
	Platform Channel `json:"platform"` // ios_push or android_push
}

// User holds contact info and notification settings.
type User struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Email   string          `json:"email"`
	Phone   string          `json:"phone"`
	Devices []Device        `json:"devices"` // one user, many devices
	OptOut  map[string]bool `json:"opt_out"` // key: category + "/" + channel
}

// Template is the wording of one kind of notification.
type Template struct {
	Title    string
	Body     string
	Category string    // users opt out per (category, channel)
	Channels []Channel // where this kind of notification may go
}

// Errors the business logic returns; the transport maps them to status codes.
var (
	ErrDuplicate   = errors.New("duplicate event id")
	ErrRateLimited = errors.New("user rate limit exceeded")
	ErrBadRequest  = errors.New("bad request")
)

// Errors a provider returns.
var (
	ErrUnavailable  = errors.New("503 provider unavailable")
	ErrLostReply    = errors.New("timeout waiting for provider reply")
	ErrUnregistered = errors.New("410 unregistered: destination no longer exists")
)

// ThrottledError is a "429 slow down" answer that says how long to wait.
type ThrottledError struct{ RetryAfter time.Duration }

func (e *ThrottledError) Error() string {
	return "429 too many requests, retry after " + e.RetryAfter.String()
}
