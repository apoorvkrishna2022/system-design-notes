// Command reader-writer-lock: a feature-flag store read on every request and
// written rarely.
package main

import (
	"fmt"
	"sync"
	"time"
)

type locker interface {
	RLock()
	RUnlock()
	Lock()
	Unlock()
}

// exclusive makes readers take the same lock as writers: the naive version.
type exclusive struct{ sync.Mutex }

func (e *exclusive) RLock()   { e.Lock() }
func (e *exclusive) RUnlock() { e.Unlock() }

type FlagStore struct {
	lock  locker
	flags map[string]bool
}

func (s *FlagStore) Enabled(name string) bool {
	s.lock.RLock()
	defer s.lock.RUnlock()
	time.Sleep(time.Millisecond) // rule evaluation done while holding the lock
	return s.flags[name]
}

func (s *FlagStore) Set(name string, on bool) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.flags[name] = on
}

func read(l locker) time.Duration {
	s := &FlagStore{lock: l, flags: map[string]bool{"new-checkout": true}}
	start := time.Now()
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { s.Enabled("new-checkout") })
	}
	wg.Wait()
	return time.Since(start).Round(time.Millisecond)
}

func main() {
	fmt.Println("WITHOUT: one mutex, 100 concurrent reads of 1ms ->", read(&exclusive{}))
	fmt.Println("WITH:    RWLock,    100 concurrent reads of 1ms ->", read(NewRWLock()))

	s := &FlagStore{lock: NewRWLock(), flags: map[string]bool{}}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 20 { // readers that never pause
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					s.Enabled("x")
				}
			}
		})
	}
	time.Sleep(5 * time.Millisecond)
	start := time.Now()
	s.Set("x", true)
	fmt.Println("Writer preference: write got in after", time.Since(start).Round(time.Millisecond), "despite 20 non-stop readers")
	close(stop)
	wg.Wait()
}
