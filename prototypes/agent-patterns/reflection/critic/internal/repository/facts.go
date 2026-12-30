// Package repository is the source of truth the critic consults. In production
// it stands for a search engine, an inventory database or another API.
package repository

import "sort"

type Facts interface {
	Lookup(key string) (int64, bool)
	Keys() []string
}

type Memory map[string]int64 // read-only after construction

func (m Memory) Lookup(key string) (int64, bool) {
	v, ok := m[key]
	return v, ok
}

func (m Memory) Keys() []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
