package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestOrderKeptConcurrencyBoundedPointsCapped(t *testing.T) {
	var mu sync.Mutex
	var active, peak int
	fake := kit.NewFake().On("skeleton", kit.Say("1. a\n2. b\n3. c\n4. d\n5. e\n6. f"))
	for i := 1; i <= 5; i++ {
		fake.On(fmt.Sprintf("point-%d", i), func(r kit.Request) (*kit.Response, error) {
			mu.Lock()
			active++
			peak = max(peak, active)
			mu.Unlock()
			time.Sleep(time.Duration(6-i) * 5 * time.Millisecond) // later points finish first
			mu.Lock()
			active--
			mu.Unlock()
			return kit.Say(fmt.Sprint(i))(r)
		})
	}
	w := New(fake, nil)
	w.Concurrency = 2
	got, err := w.Write(context.Background(), "q")
	if err != nil || len(got) != 5 || peak > 2 {
		t.Fatal(len(got), peak, err)
	}
	for i, s := range got {
		if s.Body != fmt.Sprint(i+1) {
			t.Fatal(got)
		}
	}
}

func TestFailuresAreContained(t *testing.T) {
	fake := kit.NewFake().On("skeleton", kit.Say("1. a")).On("point-1", kit.Fail(errors.New("x")), kit.Fail(errors.New("y")))
	got, err := New(fake, nil).Write(context.Background(), "q")
	if err != nil || got[0].Body != Failed {
		t.Fatal(got, err)
	}
	_, err = New(kit.NewFake(kit.Say("prose")), nil).Write(context.Background(), "q")
	if !errors.Is(err, ErrNoSkeleton) {
		t.Fatal(err)
	}
}
