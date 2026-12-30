// Package repository stores tickets. Together with domain it is the MODEL: it
// knows nothing about HTTP or HTML.
package repository

import (
	"slices"
	"strings"
	"sync"

	"prototypes/design-patterns/data-access-and-enterprise/mvc/internal/domain"
)

type Tickets struct {
	mu   sync.Mutex
	list []domain.Ticket
}

func (t *Tickets) Add(title string) (domain.Ticket, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return domain.Ticket{}, domain.ErrEmptyTitle
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	tk := domain.Ticket{ID: len(t.list) + 1, Title: title}
	t.list = append(t.list, tk)
	return tk, nil
}

func (t *Tickets) Close(id int) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if id < 1 || id > len(t.list) {
		return domain.ErrNotFound
	}
	t.list[id-1].Closed = true
	return nil
}

func (t *Tickets) All() []domain.Ticket {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.list)
}
