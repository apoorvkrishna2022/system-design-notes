// Package domain describes a problem that code can check.
package domain

type Case struct{ N, Want int64 }

// Problem has Public cases the generator may see and Hidden ones it may not.
type Problem struct {
	ID     string
	Spec   string
	Public []Case
	Hidden []Case
}
