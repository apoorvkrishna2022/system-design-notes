// Package storage is the registry. It knows the interface and nothing about
// the implementations, the same split as database/sql and database/sql/driver.
package storage

import (
	"fmt"
	"maps"
	"slices"
	"sync"
)

type Store interface {
	Put(key, val string) error
	Get(key string) (string, error)
}

// Factory builds a Store from the part of the DSN after "scheme:".
type Factory func(arg string) (Store, error)

var (
	mu        sync.RWMutex
	factories = map[string]Factory{}
)

// Register is meant to be called from a driver's init(). A duplicate name is a
// programming error, so it panics at startup.
func Register(name string, f Factory) {
	mu.Lock()
	defer mu.Unlock()
	if _, dup := factories[name]; dup || f == nil {
		panic("storage: bad or duplicate driver " + name)
	}
	factories[name] = f
}

func Drivers() []string {
	mu.RLock()
	defer mu.RUnlock()
	return slices.Sorted(maps.Keys(factories))
}

func Open(name, arg string) (Store, error) {
	mu.RLock()
	f, ok := factories[name]
	mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("storage: unknown driver %q (forgotten blank import?)", name)
	}
	return f(arg)
}
