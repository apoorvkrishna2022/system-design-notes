// Package demo runs the narrated scenarios.
package demo

import (
	"fmt"
	"time"

	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/provider"
	"prototypes/10-notification-system/internal/repository"
	"prototypes/10-notification-system/internal/retry"
	"prototypes/10-notification-system/internal/service"
)

// SeedUsers creates users u0..u(n-1), each with two phones and an email.
func SeedUsers(n int) *repository.MemoryUsers {
	db := repository.NewMemoryUsers()
	for i := range n {
		id := fmt.Sprintf("u%d", i)
		db.Update(id, func(u *domain.User) {
			u.Name, u.Email = fmt.Sprintf("User%d", i), id+"@example.test"
			u.Phone = fmt.Sprintf("+1555%07d", i)
			u.Devices = []domain.Device{{Token: "ios-" + id, Platform: domain.IOSPush}, {Token: "and-" + id, Platform: domain.AndroidPush}}
		})
	}
	return db
}

// Options returns sensible settings around the given stores.
func Options(users repository.UserRepository, log repository.NotificationLog, fakes map[domain.Channel]*provider.Fake) service.Options {
	providers := map[domain.Channel]service.Provider{}
	for ch, f := range fakes {
		providers[ch] = f
	}
	return service.Options{
		Users: repository.NewCachedUsers(users), Log: log, Providers: providers, WorkersPerChan: 4,
		Retry:      retry.Policy{MaxAttempts: 8, Base: 2 * time.Millisecond, Max: 40 * time.Millisecond},
		RatePerSec: 1, Burst: 5,
	}
}

func sale(event, user string) domain.Request {
	return domain.Request{EventID: event, UserID: user, Template: "sale", Data: map[string]string{"percent": "20"}}
}

func totals(fakes map[domain.Channel]*provider.Fake) (t provider.Stats) {
	for _, f := range fakes {
		s := f.Stats()
		t.Calls += s.Calls
		t.Unique += s.Unique
		t.Duplicates += s.Duplicates
		t.Collapsed += s.Collapsed
	}
	return
}
