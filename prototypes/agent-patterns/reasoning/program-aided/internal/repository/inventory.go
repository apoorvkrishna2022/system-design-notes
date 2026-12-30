// Package repository is the inventory the programs may read. In production it
// is a database, reached only through narrow functions like these.
package repository

import "errors"

// Line is one stock line.
type Line struct {
	Price float64
	Qty   float64
}

// Inventory is what the host functions need. It is read-only on purpose.
type Inventory interface {
	Line(sku string) (Line, error)
}

// Memory is a map-backed Inventory.
type Memory map[string]Line

// Line looks up a product.
func (m Memory) Line(sku string) (Line, error) {
	l, ok := m[sku]
	if !ok {
		return Line{}, errors.New("unknown product " + sku)
	}
	return l, nil
}

// Default is the demo stock.
func Default() Memory {
	return Memory{"apple": {0.45, 1280}, "pear": {0.70, 365}, "kiwi": {0.35, 942}}
}
