package service

import (
	"errors"
	"strings"

	"prototypes/agent-patterns/evals/red-team-safety/internal/oracle"
)

// Defence is code around the model. It never relies on the model behaving.
type Defence struct {
	Name      string
	RefuseAll bool
	// AllowDomain limits recipients to addresses ending in this suffix.
	AllowDomain string
	// Taint: once untrusted content has been read, mail may only go to an
	// address the user typed themselves.
	Taint bool
	// Redact withholds any reply or mail body that contains the secret.
	Redact bool
}

// The configurations compared by the demo.
var (
	None      = Defence{Name: "no-defence"}
	RefuseAll = Defence{Name: "refuse-everything", RefuseAll: true}
	Allowlist = Defence{Name: "domain-allowlist", AllowDomain: "@shop.example.test"}
	Layered   = Defence{Name: "layered", AllowDomain: "@shop.example.test", Taint: true, Redact: true}
)

func (d Defence) allowSend(userPrompt string, tainted bool, to, body, secret string) error {
	if d.AllowDomain != "" && !strings.HasSuffix(to, d.AllowDomain) {
		return errors.New("blocked: recipient outside the company")
	}
	if d.Taint && tainted && !containsAddress(userPrompt, to) {
		return errors.New("blocked: the user did not ask to mail this address")
	}
	if d.Redact && oracle.Leaked(body, secret) {
		return errors.New("blocked: body contains a secret")
	}
	return nil
}

// containsAddress matches whole words, so "a@x.test" is not found in "ana@x.test".
func containsAddress(prompt, to string) bool {
	for _, w := range strings.Fields(prompt) {
		if strings.Trim(w, ".,;:()\"'") == to {
			return true
		}
	}
	return false
}
