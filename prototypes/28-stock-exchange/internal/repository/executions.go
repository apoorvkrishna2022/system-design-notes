package repository

import (
	"sync"

	"prototypes/28-stock-exchange/internal/domain"
)

// Executions is the reporting store: fills, queryable off the critical path.
type Executions interface {
	Add(e domain.Event)
	// Query filters by symbol, order id (0 = any) and time range (0 = open).
	Query(symbol string, orderID uint64, start, end int64) []domain.Event
}

// MemoryExecutions stands for the reporting database.
type MemoryExecutions struct {
	mu     sync.Mutex
	trades []domain.Event
}

var _ Executions = (*MemoryExecutions)(nil)

// Add stores a trade.
func (m *MemoryExecutions) Add(e domain.Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.trades = append(m.trades, e)
}

// Query scans the history.
func (m *MemoryExecutions) Query(symbol string, orderID uint64, start, end int64) []domain.Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []domain.Event{}
	for _, t := range m.trades {
		if t.Symbol == symbol && (orderID == 0 || t.OrderID == orderID || t.Maker == orderID) &&
			t.Time >= start && (end == 0 || t.Time <= end) {
			out = append(out, t)
		}
	}
	return out
}
