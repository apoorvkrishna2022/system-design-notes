package service

import (
	"slices"

	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/repository"
)

// AddDevice is what runs when the app is installed and reports its push token.
func AddDevice(users repository.UserRepository, userID string, dev domain.Device) {
	users.Update(userID, func(u *domain.User) {
		u.Devices = append(slices.DeleteFunc(u.Devices, func(x domain.Device) bool { return x.Token == dev.Token }), dev)
	})
}

// removeDevice runs when a provider says the token is dead (app uninstalled).
func removeDevice(users repository.UserRepository, userID, token string) {
	users.Update(userID, func(u *domain.User) {
		u.Devices = slices.DeleteFunc(u.Devices, func(x domain.Device) bool { return x.Token == token })
	})
}
