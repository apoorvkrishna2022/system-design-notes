// Package domain holds the expense-report types passed between stages.
package domain

// Item is one expense line. Money is whole rupees to avoid float rounding.
type Item struct {
	Name     string `json:"name"`
	Amount   int    `json:"amount"`
	Category string `json:"category,omitempty"`
}

// Claim is the structured form of the raw note.
type Claim struct {
	Items []Item `json:"items"`
	Total int    `json:"total"` // the total STATED in the note
}
