// Package domain holds the shortener's entities and errors. It imports no
// other layer, so every layer can share it.
package domain

import (
	"errors"
	"time"
)

var (
	ErrBadURL      = errors.New("long URL must be an absolute http or https URL of at most 2048 bytes")
	ErrBadAlias    = errors.New("alias must be 3-32 base62 characters and not reserved")
	ErrTaken       = errors.New("alias already taken")
	ErrExpired     = errors.New("link expired")
	ErrNotFound    = errors.New("not found")
	ErrUnavailable = errors.New("shard unavailable for writes (primary down)")
)

// Link maps a short code to a long URL. A zero Expires means it never expires.
type Link struct {
	Code    string    `json:"code"`
	LongURL string    `json:"long_url"`
	Expires time.Time `json:"expires,omitzero"`
}

// Click is one redirect, as recorded for analytics.
type Click struct {
	Code, Referrer, IP string
	At                 time.Time
}

// LinkStats is the aggregate of the clicks on one link.
type LinkStats struct {
	Clicks         int            `json:"clicks"`
	UniqueVisitors int            `json:"unique_visitors"`
	Referrers      map[string]int `json:"referrers"`
	PerMinute      map[string]int `json:"per_minute"`
}
