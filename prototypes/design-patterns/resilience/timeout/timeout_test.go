package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// synctest gives each test a fake clock, so these timings are exact.
func TestCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err := Call(t.Context(), time.Second, func(ctx context.Context) (int, error) {
			<-ctx.Done()
			return 0, ctx.Err()
		})
		if !errors.Is(err, ErrTimeout) || time.Since(start) != time.Second {
			t.Fatalf("err=%v after %v", err, time.Since(start))
		}
		v, err := Call(t.Context(), time.Second, func(context.Context) (int, error) { return 7, nil })
		if v != 7 || err != nil {
			t.Fatalf("got %d, %v", v, err)
		}
	})
}

func TestUncooperativeFuncDoesNotBlockCaller(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		_, err := Call(t.Context(), time.Second, func(context.Context) (int, error) {
			time.Sleep(time.Minute) // ignores ctx
			return 1, nil
		})
		if !errors.Is(err, ErrTimeout) || time.Since(start) != time.Second {
			t.Fatalf("err=%v after %v", err, time.Since(start))
		}
		time.Sleep(time.Minute) // let the goroutine exit; synctest fails on leaks
	})
}
