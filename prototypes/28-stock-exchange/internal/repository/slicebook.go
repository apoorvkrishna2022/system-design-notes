package repository

// SliceBook is the naive structure: one slice per side kept in priority order.
// It is correct, but insert shifts elements and cancel scans the whole side,
// so both cost O(number of resting orders). Kept for comparison.

import (
	"cmp"
	"slices"

	"prototypes/28-stock-exchange/internal/domain"
)

// SliceBook implements Book.
type SliceBook struct{ sides [3][]domain.Order }

var _ Book = (*SliceBook)(nil)

// NewSliceBook returns an empty book.
func NewSliceBook() Book { return &SliceBook{} }

// Add inserts after all orders of equal or better price.
func (b *SliceBook) Add(o domain.Order) {
	i, _ := slices.BinarySearchFunc(b.sides[o.Side], key(o.Side, o.Price)+1, func(x domain.Order, k int64) int {
		return cmp.Compare(key(x.Side, x.Price), k)
	})
	b.sides[o.Side] = slices.Insert(b.sides[o.Side], i, o)
}

// Best is the first element.
func (b *SliceBook) Best(side domain.Side) (domain.Order, bool) {
	if len(b.sides[side]) == 0 {
		return domain.Order{}, false
	}
	return b.sides[side][0], true
}

func (b *SliceBook) find(id uint64) (domain.Side, int) {
	for _, side := range []domain.Side{domain.Buy, domain.Sell} {
		if i := slices.IndexFunc(b.sides[side], func(o domain.Order) bool { return o.ID == id }); i >= 0 {
			return side, i
		}
	}
	return domain.Buy, -1
}

// Get scans for an order.
func (b *SliceBook) Get(id uint64) (domain.Order, bool) {
	if side, i := b.find(id); i >= 0 {
		return b.sides[side][i], true
	}
	return domain.Order{}, false
}

// Reduce scans, then shifts.
func (b *SliceBook) Reduce(id uint64, qty int64) {
	side, i := b.find(id)
	if i < 0 {
		return
	}
	if b.sides[side][i].Qty -= qty; b.sides[side][i].Qty <= 0 {
		b.sides[side] = slices.Delete(b.sides[side], i, i+1)
	}
}

// Depth aggregates adjacent equal prices.
func (b *SliceBook) Depth(side domain.Side, n int) (out []domain.Level) {
	for _, o := range b.sides[side] {
		if len(out) > 0 && out[len(out)-1].Price == o.Price {
			out[len(out)-1].Qty += o.Qty
			continue
		}
		if n > 0 && len(out) == n {
			break
		}
		out = append(out, domain.Level{Price: o.Price, Qty: o.Qty})
	}
	return
}

// Orders copies the side.
func (b *SliceBook) Orders(side domain.Side) []domain.Order { return slices.Clone(b.sides[side]) }
