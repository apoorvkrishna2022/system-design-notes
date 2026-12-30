// Package repository hides where limiter state and rules live.
package repository

import "prototypes/04-rate-limiter/internal/domain"

// LimiterRepository consumes one unit of quota for a key.
//
//	*Memory  state inside this process: fast, but every gateway has its own
//	*Remote  state in the shared store: one limit across all gateways
type LimiterRepository interface {
	Take(key string, spec domain.Spec) (domain.Decision, error)
}

// CounterRepository is the simplest shared limiter ("at most limit requests"),
// implemented four ways to show the distributed race and its fixes.
type CounterRepository interface {
	Allow(key string, limit int) (bool, error)
}

// RuleRepository supplies the current rule set.
type RuleRepository interface {
	Config() *domain.Config
	Save(raw []byte) (rules int, err error)
}

var (
	_ LimiterRepository = (*Memory)(nil)
	_ LimiterRepository = (*Remote)(nil)
	_ CounterRepository = Naive{}
	_ CounterRepository = Locked{}
	_ CounterRepository = Incr{}
	_ CounterRepository = Script{}
	_ RuleRepository    = (*Rules)(nil)
)
