package main

// LineItem is the element interface. Accept is the only thing items offer to
// outside operations.
type LineItem interface{ Accept(Visitor) }

// Visitor has one method per concrete item type. Adding a type adds a method
// here, and the compiler then lists every operation that must handle it.
type Visitor interface {
	Compute(Compute)
	Storage(Storage)
	Support(Support)
	Bundle(Bundle)
}

type (
	Compute struct {
		Hours     int
		CentsHour int
	}
	Storage struct{ GB, CentsGB int }
	Support struct{ FlatCents int }
	// Bundle nests items, so visitors walk a tree.
	Bundle struct {
		Name  string
		Items []LineItem
	}
)

// Each Accept calls the method for its own type. Two dynamic dispatches (item,
// then visitor) select the code: "double dispatch".
func (c Compute) Accept(v Visitor) { v.Compute(c) }
func (s Storage) Accept(v Visitor) { v.Storage(s) }
func (s Support) Accept(v Visitor) { v.Support(s) }
func (b Bundle) Accept(v Visitor)  { v.Bundle(b) }
