package domain

// Charge is the payment provider's record of money moved.
type Charge struct {
	Ref, Nonce, Status string // status: succeeded, failed, pending
	Amount             Cents
}

// WebhookEvent is what the provider posts to us.
type WebhookEvent struct {
	ID      string `json:"id"`
	OrderID string `json:"payment_order_id"`
	Status  string `json:"status"`
}

// Mismatch classes, as in the chapter.
const (
	AutoFixable  = "classifiable, auto-fixed"
	ManualReview = "classifiable, manual"
	Unknown      = "unclassifiable"
)

// Mismatch is one disagreement between two sets of books.
type Mismatch struct {
	Class, Ref, Detail string
}
