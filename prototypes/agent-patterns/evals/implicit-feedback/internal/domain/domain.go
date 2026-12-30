// Package domain holds product-log events.
package domain

// Session is what one user did with one answer from one variant.
type Session struct {
	Variant     string
	Query, Next string // Next is the follow-up message, empty if none
	NextAfter   int    // seconds until Next
	Answer      string
	Final       string // text the user kept; empty if not accepted
	Accepted    bool
	Regenerated bool
	Thumb       int // -1, 0 (none, the usual case), +1
}
