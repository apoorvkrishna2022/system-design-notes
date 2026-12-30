package repository

// PrefixTable stores the other shape from the chapter: every prefix is a key,
// its suggestions the value (stands for a key-value store). A lookup is a
// single get with no tree walking, at the price of repeating each query under
// all of its prefixes.

import (
	"encoding/json"
	"os"
	"slices"

	"prototypes/13-search-autocomplete/internal/domain"
	"prototypes/13-search-autocomplete/internal/topk"
)

// PrefixTable implements TrieDB.
type PrefixTable string

type table struct {
	Items    []domain.Suggestion            `json:"items"`
	Prefixes map[string][]domain.Suggestion `json:"prefixes"`
}

func (p PrefixTable) Save(items []domain.Suggestion) (int, error) {
	selectors := map[string]*topk.Selector{}
	for _, it := range items {
		for i := 1; i <= len(it.Query); i++ {
			s := selectors[it.Query[:i]]
			if s == nil {
				s = topk.New(domain.Results)
				selectors[it.Query[:i]] = s
			}
			s.Offer(it)
		}
	}
	t := table{Items: slices.Clone(items), Prefixes: map[string][]domain.Suggestion{}}
	for prefix, s := range selectors {
		t.Prefixes[prefix] = s.Sorted()
	}
	data, err := json.Marshal(t)
	if err != nil {
		return 0, err
	}
	return len(data), replaceFile(string(p), data)
}

func (p PrefixTable) Load() ([]domain.Suggestion, error) {
	data, err := os.ReadFile(string(p))
	if err != nil {
		return nil, err
	}
	var t table
	err = json.Unmarshal(data, &t)
	return t.Items, err
}
