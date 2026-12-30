package demo

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/provider"
	"prototypes/10-notification-system/internal/repository"
	"prototypes/10-notification-system/internal/service"
)

type printer struct{ w io.Writer }

func (p printer) say(format string, args ...any) { fmt.Fprintf(p.w, format+"\n", args...) }
func (p printer) step(title string)              { p.say("\n=== %s ===", title) }

// Run plays every scenario. Every number printed is measured by the code.
func Run(w io.Writer) error {
	dir, err := os.MkdirTemp("", "notify-demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	p := printer{w}
	for _, scenario := range []func(printer, string) error{basics, flaky, isolation, crash} {
		if err := scenario(p, dir); err != nil {
			return err
		}
	}
	return nil
}

func start(dir, name string, o service.Options) (*service.Notifications, repository.Recovered, error) {
	if o.Log == nil {
		log, err := repository.OpenFileLog(filepath.Join(dir, name))
		if err != nil {
			return nil, repository.Recovered{}, err
		}
		o.Log = log
	}
	s, rec := service.New(o)
	return s, rec, nil
}

func basics(p printer, dir string) error {
	p.step("1. One event becomes several deliveries (templates, devices, opt-out)")
	users, fakes := SeedUsers(3), provider.Set(0, 0)
	s, _, err := start(dir, "basic.log", Options(users, nil, fakes))
	if err != nil {
		return err
	}
	defer s.Close()
	s.Delivery.Start()
	s.Users.Update("u0", func(u *domain.User) { u.OptOut["marketing/sms"] = true })
	res, err := s.Accept(sale("sale-1", "u0"))
	if err != nil {
		return err
	}
	s.Delivery.Wait(2 * time.Second)
	for _, id := range res.Deliveries {
		st, _ := s.Delivery.Status.Get(id)
		p.say("  %-45s %s", id, st)
	}
	p.say("  skipped: %v", res.Skipped)

	p.step("2. Duplicate events: the caller sends the same request 50 times at once")
	for _, naive := range []bool{true, false} {
		var gap sync.WaitGroup
		gap.Add(50)
		o := Options(SeedUsers(3), repository.MemoryLog{}, provider.Set(0, 0))
		o.Burst = 100 // keep the rate limiter out of this experiment
		name := "atomic claim          "
		if naive {
			// The gap stands for the slow database call between check and write.
			o.Dedup = &repository.NaiveDedup{Gap: func() { gap.Done(); gap.Wait() }}
			name = "naive check-then-write"
		}
		n, _ := service.New(o)
		var accepted atomic.Int32
		var wg sync.WaitGroup
		for range 50 {
			wg.Go(func() {
				if _, err := n.Accept(sale("sale-2", "u1")); err == nil {
					accepted.Add(1)
				}
			})
		}
		wg.Wait()
		p.say("  %s: %2d accepted, %2d rejected", name, accepted.Load(), 50-accepted.Load())
		n.Close()
	}
	p.say("  (naive run: all 50 are held between check and write, to force the worst case every time.)")

	p.step("3. Per-user rate limit: 12 different promos to one user (burst 5, 1/s)")
	ok, limited := 0, 0
	for i := range 12 {
		if _, err := s.Accept(sale(fmt.Sprintf("promo-%d", i), "u2")); errors.Is(err, domain.ErrRateLimited) {
			limited++
		} else if err == nil {
			ok++
		}
	}
	_, codeErr := s.Accept(domain.Request{EventID: "code-1", UserID: "u2", Template: "login_code", Data: map[string]string{"code": "4821"}})
	p.say("  accepted %d, rate limited %d; a login code still goes through: %v", ok, limited, codeErr == nil)
	p.say("  user database reads so far: %d (the other lookups came from the cache)", users.Reads.Load())
	s.Delivery.Wait(2 * time.Second)
	return nil
}

func flaky(p printer, dir string) error {
	p.step("4. Flaky providers: retry with backoff, dead-letter, dead tokens")
	fakes := provider.Set(0.30, 0.05)
	fakes[domain.IOSPush].Kill("ios-u3") // the app was uninstalled on this phone
	fakes[domain.Email].SetIdempotent(true)
	s, _, err := start(dir, "flaky.log", Options(SeedUsers(60), nil, fakes))
	if err != nil {
		return err
	}
	defer s.Close()
	s.Delivery.Start()
	for i := range 60 {
		if _, err := s.Accept(sale(fmt.Sprintf("flaky-%d", i), fmt.Sprintf("u%d", i))); err != nil {
			return err
		}
	}
	if !s.Delivery.Wait(5 * time.Second) {
		return errors.New("flaky run did not drain")
	}
	t, c := totals(fakes), s.Events.Snapshot()
	p.say("  30%% of calls fail: %d provider calls, %d retries, %d messages arrived", t.Calls, c["retry"], t.Unique)
	p.say("  dead-lettered %d, dead device tokens removed %d", c["dead_lettered"], c["token_removed"])
	p.say("  lost replies caused %d duplicate messages; %d more were stopped by the email", t.Duplicates, t.Collapsed)
	p.say("  provider's idempotency key. At-least-once delivery is not exactly-once.")
	for _, dl := range s.Delivery.Status.DeadLetters()[:1] {
		p.say("  dead letter: %s after %d attempt(s): %s", dl.Delivery.ID, dl.Delivery.Attempts, dl.Reason)
	}
	u3, _ := s.Users.Get("u3")
	p.say("  u3's devices afterwards: %d (was 2)", len(u3.Devices))
	return nil
}

func isolation(p printer, dir string) error {
	p.step("5. The SMS provider is slow: one shared queue vs one queue per channel")
	for _, shared := range []bool{true, false} {
		fakes := provider.Set(0, 0)
		fakes[domain.SMS].SetLatency(25 * time.Millisecond)
		o := Options(SeedUsers(40), repository.MemoryLog{}, fakes)
		o.SharedQueue, o.WorkersPerChan = shared, 2
		s, _ := service.New(o)
		for i := range 40 {
			if _, err := s.Accept(sale(fmt.Sprintf("iso-%d", i), fmt.Sprintf("u%d", i))); err != nil {
				return err
			}
		}
		begin := time.Now()
		s.Delivery.Start() // the queues are already full
		s.Delivery.Wait(5*time.Second, domain.IOSPush, domain.AndroidPush, domain.Email)
		others := time.Since(begin)
		backlog, _ := s.Delivery.Depth(domain.SMS)
		s.Delivery.Wait(5*time.Second, domain.SMS)
		name := map[bool]string{true: "shared queue     ", false: "queue per channel"}[shared]
		p.say("  %s: push+email done after %3d ms, SMS after %3d ms (still queued when push+email finished: %d)",
			name, others.Milliseconds(), time.Since(begin).Milliseconds(), backlog)
		s.Close()
	}
	p.say("  Trade-off: shared lets all 8 workers help with SMS; separate keeps others fast.")
	p.say("  A growing SMS queue depth is the signal to add SMS workers.")
	return nil
}

func crash(p printer, dir string) error {
	p.step("6. Crash and recovery: the process dies with work still queued")
	for _, durable := range []bool{false, true} {
		users, fakes := SeedUsers(30), provider.Set(0, 0) // both survive our crash
		o := Options(users, nil, fakes)
		if !durable {
			o.Log = repository.MemoryLog{}
		}
		s, _, err := start(dir, "crash.log", o)
		if err != nil {
			return err
		}
		owed := 0
		for i := range 30 { // workers not started: accepted, none delivered
			res, err := s.Accept(sale(fmt.Sprintf("crash-%d", i), fmt.Sprintf("u%d", i)))
			if err != nil {
				return err
			}
			owed += len(res.Deliveries)
		}
		s.Close() // "crash": every queue in memory is gone
		if durable {
			f, err := os.OpenFile(filepath.Join(dir, "crash.log"), os.O_APPEND|os.O_WRONLY, 0o600)
			if err != nil {
				return err
			}
			f.WriteString(`1234abcd {"type":"acc`) // a record cut in half by the crash
			f.Close()
		}
		s, rec, err := start(dir, "crash.log", o)
		if err != nil {
			return err
		}
		s.Delivery.Start()
		s.Delivery.Wait(5 * time.Second)
		t := totals(fakes)
		if !durable {
			p.say("  memory-only log: accepted %d deliveries, after restart %d arrived: %d LOST", owed, t.Unique, owed-t.Unique)
			s.Close()
			continue
		}
		p.say("  file log: replay found %d pending, skipped %d torn record", len(rec.Pending), rec.Corrupt)
		p.say("  after recovery: %d of %d arrived, %d duplicates", t.Unique, owed, t.Duplicates)
		_, err = s.Accept(sale("crash-0", "u0"))
		p.say("  a trigger service retries crash-0 after the restart: %v", err)

		p.step("7. Event tracking")
		id := "crash-0/email/u0@example.test"
		s.Events.RecordOnce("open", id)
		s.Events.RecordOnce("open", id)
		s.Events.RecordOnce("click", id)
		p.say("  %v", s.Events.Snapshot())
		s.Close()
	}
	return nil
}
