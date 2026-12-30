package repository

// Four ways for several gateways to share one counter. All enforce "at most
// limit requests" for a single window; only their correctness and cost differ.

import (
	"strconv"
	"sync/atomic"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/kvstore"
)

// Naive is read, decide, write as three steps. Two gateways can both read 99,
// both decide "under 100", and both write 100: the race condition.
type Naive struct{ Client *kvstore.Client }

func (n Naive) Allow(key string, limit int) (bool, error) {
	rep, err := n.Client.Do("GET", key)
	if err != nil {
		return false, err
	}
	count, _ := strconv.Atoi(rep.Str) // missing key -> 0
	if count >= limit {
		return false, nil
	}
	_, err = n.Client.Do("SET", key, strconv.Itoa(count+1))
	return err == nil, err
}

var lockOwner atomic.Int64

// Locked wraps the same steps in a distributed lock: correct, but each request
// costs four or more round trips and all requests for a key take turns.
type Locked struct{ Client *kvstore.Client }

func (l Locked) Allow(key string, limit int) (bool, error) {
	owner := strconv.FormatInt(lockOwner.Add(1), 10)
	backoff := time.Millisecond
	for {
		// The TTL means a crashed holder cannot block the key forever.
		rep, err := l.Client.Do("SETNX", key+":lock", owner, "1000")
		if err != nil {
			return false, err
		}
		if rep.Int == 1 {
			break
		}
		time.Sleep(backoff)
		backoff = min(2*backoff, 16*time.Millisecond) // exponential backoff
	}
	// Release only if still ours: if the TTL ran out, someone else holds it.
	defer l.Client.Do("DELIF", key+":lock", owner)
	return Naive(l).Allow(key, limit)
}

// Incr uses one atomic increment and judges by the value returned.
type Incr struct{ Client *kvstore.Client }

func (i Incr) Allow(key string, limit int) (bool, error) {
	rep, err := i.Client.Do("INCR", key)
	if err != nil {
		return false, err
	}
	if rep.Int == 1 {
		// Start the window. (A crash right here would leave a counter that
		// never expires; doing both steps in one script avoids that.)
		if _, err := i.Client.Do("PEXPIRE", key, "60000"); err != nil {
			return false, err
		}
	}
	return rep.Int <= int64(limit), nil
}

// Script lets the store do everything atomically, for any algorithm.
type Script struct{ Client *kvstore.Client }

func (s Script) Allow(key string, limit int) (bool, error) {
	d, err := (&Remote{s.Client}).Take(key, domain.Spec{Algorithm: "fixed_window", Limit: limit, Window: time.Hour})
	return d.Allowed, err
}
