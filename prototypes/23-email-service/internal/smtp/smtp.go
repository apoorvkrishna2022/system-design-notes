// Package smtp speaks a subset of SMTP by hand over TCP. It is a line-based
// conversation: the client sends a command, the server answers with a 3-digit
// code.
//
//	2xx done   3xx go on   4xx try again later   5xx never try again
//
// The 4xx/5xx difference drives the whole retry queue. No TLS or auth.
package smtp

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Error struct {
	Code int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("%d %s", e.Code, e.Msg) }

// Permanent reports whether retrying is pointless.
func Permanent(err error) bool {
	var s *Error
	return errors.As(err, &s) && s.Code >= 500
}

const (
	MaxMessage = 1 << 20 // real services allow about 25MB
	maxRcpts   = 100
	timeout    = 10 * time.Second
)

// clean stops an address from smuggling in extra commands.
func clean(s string) string { return strings.NewReplacer("\r", "", "\n", "").Replace(s) }
