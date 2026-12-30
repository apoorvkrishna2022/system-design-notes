// Package robots parses robots.txt following the main rules of RFC 9309:
//
//   - use the group naming our agent, otherwise the "*" group
//   - among matching Allow/Disallow rules the longest pattern wins
//   - "*" matches any run of characters, "$" anchors the end
//   - 4xx for robots.txt: no restrictions; 5xx or unreachable: fetch nothing
//
// Crawl-delay is a common extension that is not part of the RFC.
package robots

import (
	"strconv"
	"strings"
)

type rule struct {
	allow   bool
	pattern string
}

// Policy is what one host allows our crawler to do.
type Policy struct {
	rules      []rule
	CrawlDelay float64
	denyAll    bool
}

// FromResponse turns the HTTP result of fetching robots.txt into a policy.
func FromResponse(status int, body []byte, agent string) *Policy {
	switch {
	case status == 200:
		return Parse(string(body), agent)
	case status >= 400 && status < 500:
		return &Policy{} // there is no robots.txt: everything is allowed
	default:
		return &Policy{denyAll: true} // we cannot know the rules: stay away
	}
}

func Parse(text, agent string) *Policy {
	var specific, star Policy
	var foundSpecific, forUs, forStar, inAgents bool
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key, val = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(val)
		if key == "user-agent" {
			if !inAgents { // consecutive user-agent lines share one group
				forUs, forStar, inAgents = false, false, true
			}
			if val == "*" {
				forStar = true
			} else if strings.EqualFold(val, agent) {
				forUs, foundSpecific = true, true
			}
			continue
		}
		inAgents = false
		apply := func(p *Policy) {
			switch key {
			case "allow", "disallow":
				if val != "" { // "Disallow:" with no value forbids nothing
					p.rules = append(p.rules, rule{key == "allow", val})
				}
			case "crawl-delay":
				p.CrawlDelay, _ = strconv.ParseFloat(val, 64)
			}
		}
		if forUs {
			apply(&specific)
		}
		if forStar {
			apply(&star)
		}
	}
	if foundSpecific {
		return &specific
	}
	return &star
}

// Allowed applies the longest matching rule; a tie goes to Allow.
func (p *Policy) Allowed(path string) bool {
	if p.denyAll {
		return false
	}
	allowed, best := true, -1
	for _, r := range p.rules {
		if matches(r.pattern, path) && (len(r.pattern) > best || len(r.pattern) == best && r.allow) {
			allowed, best = r.allow, len(r.pattern)
		}
	}
	return allowed
}

// matches is wildcard matching with backtracking: on a mismatch, let the most
// recent "*" swallow one more character and retry.
func matches(pattern, path string) bool {
	if trimmed, anchored := strings.CutSuffix(pattern, "$"); anchored {
		pattern = trimmed
	} else {
		pattern += "*" // rules match prefixes
	}
	p, s, star, mark := 0, 0, -1, 0
	for s < len(path) {
		switch {
		case p < len(pattern) && pattern[p] == '*':
			star, mark = p, s
			p++
		case p < len(pattern) && pattern[p] == path[s]:
			p++
			s++
		case star >= 0:
			mark++
			p, s = star+1, mark
		default:
			return false
		}
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}
