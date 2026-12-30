// Package service holds the gateway's decisions: which rules apply, what to do
// when the store is down, and when to shed load. It knows nothing about HTTP
// and depends only on repository interfaces.
package service

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/repository"
)

type Stats struct {
	Allowed, Limited, Shadowed, FailedOpen, FailedClosed, LocalRejects, Shed, TooConcurrent atomic.Int64
}

type Limiter struct {
	Limits repository.LimiterRepository
	Rules  repository.RuleRepository
	Stats  Stats

	blocked sync.Map // key -> blockedUntil: rejections remembered locally

	mu       sync.Mutex
	inFlight map[string]int
	total    int
}

func New(limits repository.LimiterRepository, rules repository.RuleRepository) *Limiter {
	return &Limiter{Limits: limits, Rules: rules, inFlight: map[string]int{}}
}

// Identity is who is calling.
type Identity struct{ APIKey, IP string }

func (id Identity) key(kind string) string {
	if kind == "api_key" && id.APIKey != "" {
		return "key:" + id.APIKey
	}
	return "ip:" + id.IP
}

// Result is the combined answer of every rule matching a request.
type Result struct {
	Rule     string // the rule that rejected, or the one closest to its limit
	Decision *domain.Decision
	Delay    time.Duration
}

// Check applies all matching rules; every one must pass. (A request rejected
// by a later rule has still consumed quota from the earlier ones.)
func (l *Limiter) Check(path string, id Identity) (Result, error) {
	var res Result
	for _, rule := range l.Rules.Config().Rules {
		if !strings.HasPrefix(path, rule.PathPrefix) {
			continue
		}
		d, err := l.take(rule, id.key(rule.Key))
		if err != nil {
			// The store is unreachable. Failing open keeps the API up; for
			// sensitive endpoints (login) failing closed is safer.
			if rule.FailClosed {
				l.Stats.FailedClosed.Add(1)
				return res, domain.ErrLimiterDown
			}
			l.Stats.FailedOpen.Add(1)
			continue
		}
		if !d.Allowed {
			if rule.Shadow {
				l.Stats.Shadowed.Add(1)
				continue
			}
			l.Stats.Limited.Add(1)
			return Result{Rule: rule.Name, Decision: &d}, nil
		}
		res.Delay = max(res.Delay, d.Delay)
		if res.Decision == nil || d.Remaining < res.Decision.Remaining {
			res.Rule, res.Decision = rule.Name, &d
		}
	}
	l.Stats.Allowed.Add(1)
	return res, nil
}

type blockedUntil struct {
	until time.Time
	spec  domain.Spec // a changed rule invalidates the cached rejection
}

// take asks the repository, but remembers rejections locally: during a flood
// the blocked client costs a map lookup instead of a network call.
func (l *Limiter) take(rule domain.Rule, client string) (domain.Decision, error) {
	key := rule.Name + "|" + client
	if v, ok := l.blocked.Load(key); ok {
		b := v.(blockedUntil)
		if wait := time.Until(b.until); wait > 0 && b.spec == rule.Spec {
			l.Stats.LocalRejects.Add(1)
			return domain.Decision{Limit: rule.Spec.Limit, RetryAfter: wait, Reset: wait}, nil
		}
		l.blocked.Delete(key)
	}
	d, err := l.Limits.Take(key, rule.Spec)
	if err == nil && !d.Allowed && d.RetryAfter > 0 {
		l.blocked.Store(key, blockedUntil{time.Now().Add(d.RetryAfter), rule.Spec})
	}
	return d, err
}
