// Package repository serves orders and policies. Each specialist is given only
// the repository it needs: that is least privilege.
package repository

import "prototypes/agent-patterns/multi-agent/agents-as-tools/internal/domain"

// Orders looks up purchases.
type Orders interface {
	Order(id string) (domain.Order, error)
}

// Policies looks up return rules.
type Policies interface {
	Policy(item string) (domain.Policy, error)
}

// Shop is an in-memory implementation of both, read-only after construction.
type Shop struct {
	orders   map[string]domain.Order
	policies map[string]domain.Policy
}

// NewShop indexes the records.
func NewShop(orders []domain.Order, policies []domain.Policy) *Shop {
	s := &Shop{map[string]domain.Order{}, map[string]domain.Policy{}}
	for _, o := range orders {
		s.orders[o.ID] = o
	}
	for _, p := range policies {
		s.policies[p.Item] = p
	}
	return s
}

// Order implements Orders.
func (s *Shop) Order(id string) (domain.Order, error) {
	o, ok := s.orders[id]
	if !ok {
		return o, domain.ErrNotFound
	}
	return o, nil
}

// Policy implements Policies.
func (s *Shop) Policy(item string) (domain.Policy, error) {
	p, ok := s.policies[item]
	if !ok {
		return p, domain.ErrNotFound
	}
	return p, nil
}
