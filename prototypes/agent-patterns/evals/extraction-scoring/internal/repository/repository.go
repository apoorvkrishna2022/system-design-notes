// Package repository stores gold records and model replies.
package repository

import (
	"prototypes/agent-patterns/evals/extraction-scoring/internal/domain"
)

// Invoices is the gold data the eval reads. In production this is a versioned
// dataset store; here it is in memory so runs are deterministic.
type Invoices interface {
	Schema() map[string]domain.Kind
	Docs() []domain.Doc
}

// Memory is the in-process implementation.
type Memory struct{}

// NewMemory returns the fixture repository.
func NewMemory() Memory { return Memory{} }

func gold(no, vendor, date, total string) map[string]string {
	return map[string]string{"invoice_no": no, "vendor": vendor, "date": date, "total": total}
}

// docs holds hand-written gold records and scripted model replies.
var docs = []domain.Doc{
	{ID: "d1", Gold: gold("INV-001", "Acme Tools Ltd", "2026-03-05", "1200.00"),
		Reply: `{"invoice_no":"INV-001","vendor":"acme tools ltd.","date":"5 March 2026","total":"$1,200"}`},
	{ID: "d2", Gold: gold("INV-002", "Blue River Foods", "2026-04-11", "89.50"),
		Reply: `{"invoice_no":"INV-002","vendor":"Blue River","date":"2026-04-11","total":"8950"}`},
	{ID: "d3", Gold: gold("INV-003", "Corner Print Co", "2026-05-20", "430.00"),
		Reply: `{"invoice_no":"INV-003","vendor":"Corner Print Co","date":"2026-05-20","total":"43.00","po_number":"PO-7781"}`},
	{ID: "d4", Gold: gold("INV-004", "Delta Cabs", "2026-06-02", "15.75"),
		Reply: "Sure! Here is the data: invoice INV-004, Delta Cabs"},
}

// Schema lists the fields the extractor was asked for.
func (Memory) Schema() map[string]domain.Kind {
	return map[string]domain.Kind{"invoice_no": domain.ID, "vendor": domain.Text, "date": domain.Date, "total": domain.Money, "po_number": domain.ID}
}

// Docs returns the gold records with their stored replies.
func (Memory) Docs() []domain.Doc { return docs }
