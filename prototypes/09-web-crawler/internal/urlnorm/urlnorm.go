// Package urlnorm canonicalises URLs. Different spellings of one address must
// compare equal, or the crawler fetches the same page many times.
package urlnorm

import (
	"net/url"
	"strings"
)

// Normalize resolves href against base. It returns the canonical URL and host,
// and false for links a crawler cannot follow (mailto:, javascript:, ...).
func Normalize(base, href string) (string, string, bool) {
	b, err := url.Parse(base)
	if err != nil {
		return "", "", false
	}
	u, err := b.Parse(strings.TrimSpace(href)) // resolves ../ and relative paths
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", false
	}
	port := ":80" // only the scheme's own default port is redundant
	if u.Scheme == "https" {
		port = ":443"
	}
	u.Host = strings.TrimSuffix(strings.ToLower(u.Host), port)
	u.Fragment = "" // #section is the same document
	if u.Path == "" {
		u.Path = "/"
	}
	q := u.Query()
	for name := range q {
		// Tracking and session parameters do not change what is served.
		if name == "sessionid" || strings.HasPrefix(name, "utm_") {
			q.Del(name)
		}
	}
	u.RawQuery = q.Encode() // also sorts the parameters
	return u.String(), u.Host, true
}
