// Package domain holds the invoice task and check results.
package domain

// Line is one invoice line. Money is in integer cents so sums are exact.
type Line struct {
	SKU       string `json:"sku"`
	Qty       int    `json:"qty"`
	UnitCents int    `json:"unit_cents"`
}

// Invoice is what the model must produce.
type Invoice struct {
	Lines      []Line `json:"lines"`
	TotalCents int    `json:"total_cents"`
}

// Order is the ground truth the checks compare against: it is data the program
// already has, so no judge is needed.
type Order struct {
	ID     string
	Qty    map[string]int // SKU -> quantity ordered
	Prices map[string]int // SKU -> catalogue price in cents
}

// Finding is the outcome of one named check.
type Finding struct {
	Check string
	Err   error // nil means passed
}

// Report is every finding for one reply.
type Report []Finding

// Pass is true only if every check passed. An average would let a correct
// format hide a wrong total.
func (r Report) Pass() bool {
	for _, f := range r {
		if f.Err != nil {
			return false
		}
	}
	return len(r) > 0
}
