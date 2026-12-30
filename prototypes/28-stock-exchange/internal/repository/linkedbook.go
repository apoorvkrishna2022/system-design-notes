package repository

// LinkedBook is the efficient structure from the chapter:
//
//	skip list: price -> level            best price O(1), new price O(log P)
//	level: doubly linked list of orders  append and pop-front O(1)
//	map: order id -> list node           cancel O(1), no scanning

import (
	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/skiplist"
)

type orderNode struct {
	order      domain.Order
	prev, next *orderNode
}

type level struct {
	price, total int64
	head, tail   *orderNode
}

// LinkedBook implements Book.
type LinkedBook struct {
	sides [3]*skiplist.List[*level] // indexed by domain.Side
	byID  map[uint64]*orderNode
}

var _ Book = (*LinkedBook)(nil)

// NewLinkedBook returns an empty book.
func NewLinkedBook() Book {
	b := &LinkedBook{byID: map[uint64]*orderNode{}}
	b.sides[domain.Buy] = skiplist.New[*level]()
	b.sides[domain.Sell] = skiplist.New[*level]()
	return b
}

// Add appends to the tail of the price level.
func (b *LinkedBook) Add(o domain.Order) {
	list := b.sides[o.Side]
	l, ok := list.Get(key(o.Side, o.Price))
	if !ok {
		l = &level{price: o.Price}
		list.Set(key(o.Side, o.Price), l)
	}
	n := &orderNode{order: o, prev: l.tail}
	if l.tail == nil {
		l.head = n
	} else {
		l.tail.next = n
	}
	l.tail = n
	l.total += o.Qty
	b.byID[o.ID] = n
}

// Best is the head of the first level.
func (b *LinkedBook) Best(side domain.Side) (domain.Order, bool) {
	if l, ok := b.sides[side].Min(); ok {
		return l.head.order, true
	}
	return domain.Order{}, false
}

// Get finds a resting order by id.
func (b *LinkedBook) Get(id uint64) (domain.Order, bool) {
	if n, ok := b.byID[id]; ok {
		return n.order, true
	}
	return domain.Order{}, false
}

// Reduce fills or cancels; an empty order is unlinked from its neighbours.
func (b *LinkedBook) Reduce(id uint64, qty int64) {
	n, ok := b.byID[id]
	if !ok {
		return
	}
	k := key(n.order.Side, n.order.Price)
	l, _ := b.sides[n.order.Side].Get(k)
	n.order.Qty -= qty
	l.total -= qty
	if n.order.Qty > 0 {
		return
	}
	if n.prev == nil {
		l.head = n.next
	} else {
		n.prev.next = n.next
	}
	if n.next == nil {
		l.tail = n.prev
	} else {
		n.next.prev = n.prev
	}
	delete(b.byID, id)
	if l.head == nil {
		b.sides[n.order.Side].Delete(k)
	}
}

// Depth is the L1 (n=1) or L2 view.
func (b *LinkedBook) Depth(side domain.Side, n int) (out []domain.Level) {
	b.sides[side].Ascend(func(l *level) bool {
		out = append(out, domain.Level{Price: l.price, Qty: l.total})
		return n <= 0 || len(out) < n
	})
	return
}

// Orders is the L3 view.
func (b *LinkedBook) Orders(side domain.Side) (out []domain.Order) {
	b.sides[side].Ascend(func(l *level) bool {
		for n := l.head; n != nil; n = n.next {
			out = append(out, n.order)
		}
		return true
	})
	return
}
