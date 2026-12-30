package main

import (
	"errors"
	"strings"
)

// Email can only be built through ParseEmail, so holding one proves it was
// validated. (The zero value is the one exception Go cannot prevent.)
type Email struct{ addr string }

func ParseEmail(s string) (Email, error) {
	local, domain, ok := strings.Cut(strings.TrimSpace(s), "@")
	if !ok || local == "" || !strings.Contains(domain, ".") || strings.ContainsAny(local+domain, "@ ") {
		return Email{}, errors.New("invalid email")
	}
	return Email{local + "@" + strings.ToLower(domain)}, nil // domains ignore case
}

func (e Email) String() string { return e.addr }
