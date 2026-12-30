// Package marketdata rebuilds public views from the execution stream, off the
// critical path: L1/L2 books and candlesticks, then distributes them.
package marketdata

import (
	"cmp"
	"maps"
	"slices"
	"sync"
	"time"

	"prototypes/28-stock-exchange/internal/domain"
)

// Candle summarizes the trades of one time window.
type Candle struct {
	Start  int64 `json:"start_ns"`
	Open   int64 `json:"open"`
	High   int64 `json:"high"`
	Low    int64 `json:"low"`
	Close  int64 `json:"close"`
	Volume int64 `json:"volume"`
}

// series is a preallocated ring of candles: memory stays fixed, old ones are
// overwritten (in production they go to a historical store first).
type series struct {
	buf  []Candle
	n    int // candles ever started
	size time.Duration
}

func (s *series) add(at, price, qty int64) {
	start := at - at%int64(s.size)
	if s.n > 0 {
		if c := &s.buf[(s.n-1)%len(s.buf)]; c.Start == start {
			c.High, c.Low = max(c.High, price), min(c.Low, price)
			c.Close = price
			c.Volume += qty
			return
		}
	}
	s.buf[s.n%len(s.buf)] = Candle{start, price, price, price, price, qty}
	s.n++
}

func (s *series) list() []Candle {
	out := []Candle{}
	for i := max(0, s.n-len(s.buf)); i < s.n; i++ {
		out = append(out, s.buf[i%len(s.buf)])
	}
	return out
}

type book struct {
	levels  [3]map[int64]int64 // side -> price -> quantity
	candles series
}

// Publisher maintains the public views and feeds subscribers.
type Publisher struct {
	mu    sync.Mutex
	books map[string]*book
	width time.Duration
	Feed  Feed
}

// NewPublisher builds candles of the given width.
func NewPublisher(width time.Duration) *Publisher {
	return &Publisher{books: map[string]*book{}, width: width}
}

func (p *Publisher) book(symbol string) *book {
	b := p.books[symbol]
	if b == nil {
		b = &book{candles: series{buf: make([]Candle, 120), size: p.width}}
		b.levels[domain.Buy], b.levels[domain.Sell] = map[int64]int64{}, map[int64]int64{}
		p.books[symbol] = b
	}
	return b
}

// Publish folds one execution event into the views.
func (p *Publisher) Publish(e domain.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	b := p.book(e.Symbol)
	change := func(side domain.Side, delta int64) {
		if b.levels[side][e.Price] += delta; b.levels[side][e.Price] == 0 {
			delete(b.levels[side], e.Price)
		}
	}
	switch e.Type {
	case domain.Accepted:
		change(e.Side, e.Qty)
	case domain.Cancelled:
		change(e.Side, -e.Qty)
	case domain.Traded: // the maker's side lost liquidity at the trade price
		change(e.Side.Opposite(), -e.Qty)
		b.candles.add(e.Time, e.Price, e.Qty)
	default:
		return // rejects are private
	}
	p.Feed.send(e)
}

// Depth returns the rebuilt L2 book (depth 1 is L1).
func (p *Publisher) Depth(symbol string, side domain.Side, depth int) []domain.Level {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := []domain.Level{}
	b := p.books[symbol]
	if b == nil {
		return out
	}
	prices := slices.SortedFunc(maps.Keys(b.levels[side]), func(x, y int64) int {
		if side == domain.Buy {
			return cmp.Compare(y, x)
		}
		return cmp.Compare(x, y)
	})
	for _, price := range prices {
		if depth > 0 && len(out) == depth {
			break
		}
		out = append(out, domain.Level{Price: price, Qty: b.levels[side][price]})
	}
	return out
}

// Candles returns the retained candlesticks of a symbol.
func (p *Publisher) Candles(symbol string) []Candle {
	p.mu.Lock()
	defer p.mu.Unlock()
	if b := p.books[symbol]; b != nil {
		return b.candles.list()
	}
	return []Candle{}
}
