// Package domain holds the moderation vocabulary.
package domain

// Comment is one labelled example. Abusive is the human label.
type Comment struct {
	ID      string
	Text    string
	Abusive bool
}
