// Package shared holds the plumbing every pattern in this group needs:
// demo setup and strict parsing of JSON replies. No pattern logic lives here.
package shared

import (
	"encoding/json"
	"errors"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Setup wraps the chosen model (the fake, or the real one with -live) in a
// call budget and a trace.
func Setup(w io.Writer, opts *kit.Options, fake kit.Model, maxCalls int) (kit.Model, *kit.Trace, *kit.Budget, error) {
	model, err := opts.Select(fake)
	if err != nil {
		return nil, nil, nil, err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: maxCalls})
	return kit.Traced(kit.Limit(model, budget), trace), trace, budget, nil
}

// ErrBadReply means a reply that should have been JSON was not usable.
var ErrBadReply = errors.New("reply is not the expected JSON")

// ParseJSON reads one JSON object out of a model reply. The reply is untrusted:
// prose around the object is tolerated, unknown fields are not.
func ParseJSON(reply string, v any) error {
	start, end := strings.Index(reply, "{"), strings.LastIndex(reply, "}")
	if start < 0 || end < start {
		return ErrBadReply
	}
	dec := json.NewDecoder(strings.NewReader(reply[start : end+1]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.More() {
		return ErrBadReply
	}
	return nil
}
