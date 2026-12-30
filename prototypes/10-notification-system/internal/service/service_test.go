package service_test

import (
	"errors"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"prototypes/10-notification-system/internal/demo"
	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/provider"
	"prototypes/10-notification-system/internal/repository"
	"prototypes/10-notification-system/internal/service"
)

func sale(event, user string) domain.Request {
	return domain.Request{EventID: event, UserID: user, Template: "sale", Data: map[string]string{"percent": "5"}}
}

func newService(t *testing.T, fakes map[domain.Channel]*provider.Fake, change func(*service.Options)) *service.Notifications {
	t.Helper()
	o := demo.Options(demo.SeedUsers(5), repository.MemoryLog{}, fakes)
	if change != nil {
		change(&o)
	}
	s, _ := service.New(o)
	t.Cleanup(s.Close)
	s.Delivery.Start()
	return s
}

func unique(fakes map[domain.Channel]*provider.Fake) (n, dup int) {
	for _, f := range fakes {
		n, dup = n+f.Stats().Unique, dup+f.Stats().Duplicates
	}
	return
}

func TestConcurrentDuplicatesAcceptedOnce(t *testing.T) {
	fakes := provider.Set(0, 0)
	s := newService(t, fakes, nil)
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if _, err := s.Accept(sale("e1", "u0")); err == nil {
				ok.Add(1)
			}
		})
	}
	wg.Wait()
	s.Delivery.Wait(2 * time.Second)
	if n, dup := unique(fakes); ok.Load() != 1 || n != 4 || dup != 0 {
		t.Fatalf("accepted=%d unique=%d dup=%d", ok.Load(), n, dup)
	}
}

func TestRejectedRequestCanBeRetriedWithSameEventID(t *testing.T) {
	s := newService(t, provider.Set(0, 0), func(o *service.Options) { o.Burst, o.RatePerSec = 1, 0 })
	if _, err := s.Accept(sale("a", "u0")); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second try must still say "rate limited", not "duplicate"
		if _, err := s.Accept(sale("b", "u0")); !errors.Is(err, domain.ErrRateLimited) {
			t.Fatal(err)
		}
	}
}

func TestOptOut(t *testing.T) {
	s := newService(t, provider.Set(0, 0), nil)
	s.Users.Update("u0", func(u *domain.User) { u.OptOut["marketing/email"] = true })
	res, err := s.Accept(sale("e", "u0"))
	if err != nil || len(res.Deliveries) != 3 || len(res.Skipped) != 1 {
		t.Fatal(res, err)
	}
}

func TestMissingTemplateValueIsRejected(t *testing.T) {
	s := newService(t, provider.Set(0, 0), nil)
	_, err := s.Accept(domain.Request{EventID: "e", UserID: "u0", Template: "sale"})
	if !errors.Is(err, domain.ErrBadRequest) {
		t.Fatal(err)
	}
}

func TestRetryThenDeadLetter(t *testing.T) {
	fakes := provider.Set(0, 0)
	fakes[domain.SMS].SetDown(true)
	s := newService(t, fakes, func(o *service.Options) { o.Retry.MaxAttempts = 3 })
	s.Accept(domain.Request{EventID: "c", UserID: "u0", Template: "login_code", Data: map[string]string{"code": "1"}})
	if !s.Delivery.Wait(2 * time.Second) {
		t.Fatal("not drained")
	}
	dl := s.Delivery.Status.DeadLetters()
	if len(dl) != 1 || dl[0].Delivery.Attempts != 3 {
		t.Fatalf("%+v", dl)
	}
}

func TestDeadTokenIsRemoved(t *testing.T) {
	fakes := provider.Set(0, 0)
	fakes[domain.IOSPush].Kill("ios-u0")
	s := newService(t, fakes, nil)
	s.Accept(sale("e", "u0"))
	s.Delivery.Wait(2 * time.Second)
	if u, _ := s.Users.Get("u0"); len(u.Devices) != 1 {
		t.Fatal(u.Devices)
	}
}

// The central guarantee: nothing acknowledged is lost by a crash, and dedup
// survives the restart.
func TestCrashRecoveryLosesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "n.log")
	users, fakes := demo.SeedUsers(5), provider.Set(0, 0)
	start := func() (*service.Notifications, repository.Recovered) {
		l, err := repository.OpenFileLog(path)
		if err != nil {
			t.Fatal(err)
		}
		return service.New(demo.Options(users, l, fakes))
	}
	s, _ := start()
	for i := range 5 {
		if _, err := s.Accept(sale("e"+strconv.Itoa(i), "u"+strconv.Itoa(i))); err != nil {
			t.Fatal(err)
		}
	}
	s.Close() // workers never ran

	s, rec := start()
	defer s.Close()
	if len(rec.Pending) != 20 {
		t.Fatal(len(rec.Pending))
	}
	s.Delivery.Start()
	s.Delivery.Wait(2 * time.Second)
	if n, _ := unique(fakes); n != 20 {
		t.Fatal("delivered", n)
	}
	if _, err := s.Accept(sale("e0", "u0")); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatal("dedup lost in restart:", err)
	}
}
