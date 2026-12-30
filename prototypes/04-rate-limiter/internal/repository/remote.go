package repository

import (
	"errors"
	"strconv"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/kvstore"
)

// Remote keeps state in the shared store and updates it atomically there.
type Remote struct{ Client *kvstore.Client }

func (r *Remote) Take(key string, s domain.Spec) (domain.Decision, error) {
	rep, err := r.Client.Do("TAKE", key, s.Algorithm, strconv.Itoa(s.Limit),
		strconv.FormatInt(s.Window.Milliseconds(), 10), strconv.Itoa(s.Burst))
	if err != nil {
		return domain.Decision{}, err
	}
	v := rep.List
	if len(v) != 6 {
		return domain.Decision{}, errors.New("bad TAKE reply")
	}
	us := func(n int64) time.Duration { return time.Duration(n) * time.Microsecond }
	return domain.Decision{Allowed: v[0] == 1, Limit: int(v[1]), Remaining: int(v[2]),
		RetryAfter: us(v[3]), Reset: us(v[4]), Delay: us(v[5])}, nil
}
