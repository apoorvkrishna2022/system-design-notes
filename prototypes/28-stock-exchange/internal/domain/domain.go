// Package domain holds the exchange's entities. Prices and cash are integers
// (cents): no floating point anywhere. It imports no other layer.
package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Side of an order.
type Side uint8

// Sides.
const (
	Buy  Side = 1
	Sell Side = 2
)

// Opposite returns the other side.
func (s Side) Opposite() Side { return 3 - s }

func (s Side) String() string {
	if s == Buy {
		return "buy"
	}
	return "sell"
}

// CommandType is what a client asks for.
type CommandType uint8

// Commands.
const (
	NewOrder    CommandType = 1
	CancelOrder CommandType = 2
)

// Command is an inbound request. Seq and Time are stamped by the sequencer; they
// are the only source of order and of "now" that the core may use.
type Command struct {
	Seq     uint64      `json:"seq"`
	Time    int64       `json:"time_ns"`
	Type    CommandType `json:"type"`
	User    string      `json:"user"`
	Symbol  string      `json:"symbol"`
	Side    Side        `json:"side"`
	Price   int64       `json:"price_cents"`
	Qty     int64       `json:"quantity"`
	OrderID uint64      `json:"order_id,omitempty"` // cancel target
}

// Limits that keep price*quantity far from overflow and fit the log record.
const (
	MaxSymbol = 8
	MaxUser   = 16
	MaxPrice  = 100_000_000
	MaxQty    = 10_000_000
)

// Validate checks the shape of a command (not risk or funds).
func (c Command) Validate() error {
	bad := func(msg string) error { return fmt.Errorf("%w: %s", ErrInvalid, msg) }
	switch {
	case c.User == "" || len(c.User) > MaxUser || c.Symbol == "" || len(c.Symbol) > MaxSymbol:
		return bad("user (max 16) and symbol (max 8) are required")
	case strings.ContainsRune(c.User+c.Symbol, 0): // the log pads names with NUL
		return bad("user and symbol must not contain NUL")
	case c.Type == CancelOrder:
		return nil
	case c.Type != NewOrder || (c.Side != Buy && c.Side != Sell):
		return bad("need a buy or sell limit order, or a cancel")
	case c.Price <= 0 || c.Price > MaxPrice || c.Qty <= 0 || c.Qty > MaxQty:
		return bad("price or quantity out of range")
	}
	return nil
}

// Order is a limit order resting in (or passing through) a book.
type Order struct {
	ID     uint64 `json:"order_id"` // the sequence number of its NewOrder
	User   string `json:"user"`
	Symbol string `json:"symbol"`
	Side   Side   `json:"side"`
	Price  int64  `json:"price_cents"`
	Qty    int64  `json:"remaining"`
	Day    int64  `json:"-"` // trading day it was placed, for the daily limit
}

// Level is one price of the book with its total quantity.
type Level struct {
	Price int64 `json:"price_cents"`
	Qty   int64 `json:"quantity"`
}

// EventType is what happened.
type EventType string

// Events.
const (
	Accepted  EventType = "accepted" // the order now rests with Qty remaining
	Traded    EventType = "trade"
	Cancelled EventType = "cancelled"
	Rejected  EventType = "rejected"
)

// Event is an outbound result. Seq numbers the outbound stream.
type Event struct {
	Seq     uint64    `json:"seq"`
	Command uint64    `json:"command_seq"`
	Time    int64     `json:"time_ns"`
	Type    EventType `json:"type"`
	Symbol  string    `json:"symbol"`
	OrderID uint64    `json:"order_id"` // the incoming (taker) order for trades
	Maker   uint64    `json:"maker_order_id,omitempty"`
	User    string    `json:"user"`
	MUser   string    `json:"maker_user,omitempty"`
	Side    Side      `json:"side"` // of OrderID
	Price   int64     `json:"price_cents"`
	Qty     int64     `json:"quantity"`
	Reason  string    `json:"reason,omitempty"`
}

// Domain errors.
var (
	ErrInvalid  = errors.New("invalid order")
	ErrFunds    = errors.New("insufficient funds or shares")
	ErrRisk     = errors.New("daily volume limit exceeded")
	ErrNotFound = errors.New("order not found (already filled or cancelled)")
	ErrSequence = errors.New("out-of-order sequence number")
	ErrLogFull  = errors.New("command log is full")
)
