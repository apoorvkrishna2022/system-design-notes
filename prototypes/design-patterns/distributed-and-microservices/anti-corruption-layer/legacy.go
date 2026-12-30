package main

import "errors"

// LegacyCRM returns fixed-width records with cryptic codes. We cannot change it.
//
//	cols 0-6 id | 6-26 name (LAST,FIRST) | 26 status | 27-36 balance, paise |
//	36 sign | 37-45 birth date DDMMYYYY
type LegacyCRM map[string]string

var ErrNotFound = errors.New("customer not found")

func (l LegacyCRM) FetchRec(id string) (string, error) {
	r, ok := l[id]
	if !ok {
		return "", ErrNotFound
	}
	return r, nil
}
