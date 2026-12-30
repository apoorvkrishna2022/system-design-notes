package service

// The query service. The index is immutable; a rebuild constructs a complete
// new one off to the side and then swaps a single pointer. A request therefore
// sees the old index or the new one, never something in between, and readers
// take no locks.

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"prototypes/13-search-autocomplete/internal/domain"
	"prototypes/13-search-autocomplete/internal/repository"
	"prototypes/13-search-autocomplete/internal/trie"
)

// cachedPerNode is deliberately larger than domain.Results, so that there are
// spares when the filter removes some.
const cachedPerNode = 10

// Filter is the layer that keeps unwanted suggestions out. A rule takes effect
// on the next request, long before the next trie build.
type Filter struct {
	mu      sync.RWMutex
	blocked []string
}

// Block hides every suggestion containing the term as a whole word or phrase.
func (f *Filter) Block(term string) {
	if term = strings.TrimSpace(domain.Normalize(term)); term == "" {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.blocked = append(f.blocked, term)
}

func (f *Filter) Allows(query string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return !slices.ContainsFunc(f.blocked, func(term string) bool {
		return strings.Contains(" "+query+" ", " "+term+" ")
	})
}

// Apply returns at most k allowed suggestions.
func (f *Filter) Apply(in []domain.Suggestion, k int) []domain.Suggestion {
	out := make([]domain.Suggestion, 0, k)
	for _, s := range in {
		if len(out) < k && f.Allows(s.Query) {
			out = append(out, s)
		}
	}
	return out
}

// Suggester serves one copy of the index.
type Suggester struct {
	current atomic.Pointer[trie.Trie]
	Filter  *Filter
}

// Publish builds a new trie from items and swaps it in. Blocked queries are
// left out altogether: this is the asynchronous physical removal.
func (s *Suggester) Publish(items []domain.Suggestion) *trie.Trie {
	kept := make([]domain.Suggestion, 0, len(items))
	for _, it := range items {
		if s.Filter.Allows(it.Query) {
			kept = append(kept, it)
		}
	}
	t := trie.Build(kept, cachedPerNode)
	s.current.Store(t)
	return t
}

// Index returns the live trie, or nil before the first Publish.
func (s *Suggester) Index() *trie.Trie { return s.current.Load() }

func (s *Suggester) Suggest(prefix string) ([]domain.Suggestion, error) {
	t := s.Index()
	if t == nil {
		return nil, domain.ErrNoData
	}
	p := domain.Normalize(prefix)
	if p == "" {
		return []domain.Suggestion{}, nil
	}
	return s.Filter.Apply(t.Top(p, cachedPerNode), domain.Results), nil
}

// Rebuild is the worker's job: aggregate table in, persisted and served out.
func (s *Suggester) Rebuild(items []domain.Suggestion, db repository.TrieDB) (int, error) {
	n, err := db.Save(items)
	if err != nil {
		return 0, err
	}
	s.Publish(items)
	return n, nil
}
