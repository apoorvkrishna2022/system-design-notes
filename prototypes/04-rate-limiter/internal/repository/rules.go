package repository

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/ratelimit"
)

// Rules holds the parsed rule file and swaps it atomically on reload, so a
// request sees either the old rules or the new ones, never a mix. Production
// gateways pull rules like this from a config service.
type Rules struct{ current atomic.Pointer[domain.Config] }

func NewRules(raw []byte) (*Rules, error) {
	r := &Rules{}
	_, err := r.Save(raw)
	return r, err
}

func (r *Rules) Config() *domain.Config { return r.current.Load() }

// Save validates first: a typo must never reach the gateways.
func (r *Rules) Save(raw []byte) (int, error) {
	cfg, err := parse(raw)
	if err != nil {
		return 0, err
	}
	r.current.Store(cfg)
	return len(cfg.Rules), nil
}

type fileRule struct {
	Name       string `json:"name"`
	PathPrefix string `json:"path_prefix"`
	Key        string `json:"key"`
	Algorithm  string `json:"algorithm"`
	Limit      int    `json:"limit"`
	Window     string `json:"window"` // "1s", "1m"
	Burst      int    `json:"burst"`
	Shadow     bool   `json:"shadow"`
	FailClosed bool   `json:"fail_closed"`
}

type file struct {
	MaxConcurrentPerClient int        `json:"max_concurrent_per_client"`
	Capacity               int        `json:"capacity"`
	ReservedForCritical    float64    `json:"reserved_for_critical"`
	Rules                  []fileRule `json:"rules"`
}

func parse(raw []byte) (*domain.Config, error) {
	var f file
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	cfg := &domain.Config{MaxConcurrentPerClient: f.MaxConcurrentPerClient,
		Capacity: f.Capacity, ReservedForCritical: f.ReservedForCritical}
	for _, r := range f.Rules {
		window, err := time.ParseDuration(r.Window)
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", r.Name, err)
		}
		spec := domain.Spec{Algorithm: r.Algorithm, Limit: r.Limit, Window: window, Burst: r.Burst}
		if _, err := ratelimit.New(spec); err != nil {
			return nil, fmt.Errorf("rule %q: %w", r.Name, err)
		}
		if r.Name == "" || r.Key != "api_key" && r.Key != "ip" {
			return nil, fmt.Errorf("rule %q: needs a name and key api_key|ip", r.Name)
		}
		cfg.Rules = append(cfg.Rules, domain.Rule{Name: r.Name, PathPrefix: r.PathPrefix, Key: r.Key,
			Spec: spec, Shadow: r.Shadow, FailClosed: r.FailClosed})
	}
	return cfg, nil
}

// DefaultRules is the built-in rule file.
const DefaultRules = `{
  "max_concurrent_per_client": 5,
  "capacity": 20,
  "reserved_for_critical": 0.5,
  "rules": [
    {"name": "login",   "path_prefix": "/login",      "key": "ip",      "algorithm": "sliding_log",     "limit": 5,   "window": "1m", "fail_closed": true},
    {"name": "charges", "path_prefix": "/v1/charges", "key": "api_key", "algorithm": "token_bucket",    "limit": 5,   "window": "1s", "burst": 10},
    {"name": "export",  "path_prefix": "/v1/export",  "key": "api_key", "algorithm": "leaky_bucket",    "limit": 10,  "window": "1s", "burst": 3},
    {"name": "api",     "path_prefix": "/v1/",        "key": "api_key", "algorithm": "sliding_counter", "limit": 100, "window": "1m"}
  ]
}`
