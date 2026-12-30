package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"prototypes/09-web-crawler/internal/domain"
	"prototypes/09-web-crawler/internal/repository"
)

type oneRuleWeb struct{ pages []string }

func (w *oneRuleWeb) Fetch(_ context.Context, _, u string) (domain.Response, error) {
	if strings.HasSuffix(u, "/robots.txt") {
		return domain.Response{Status: 200, Body: []byte("User-agent: *\nDisallow: /private/\n")}, nil
	}
	w.pages = append(w.pages, u)
	return domain.Response{Status: 200, ContentType: "text/plain"}, nil
}

func (*oneRuleWeb) Resolve(string) (string, error) { return "ip", nil }

// robots.txt rules must apply however the URL is spelled.
func TestRobotsAppliesToHTTPSAndUserinfoURLs(t *testing.T) {
	for _, u := range []string{"http://a.test/private/x", "https://a.test/private/x", "http://me@a.test/private/x"} {
		web := &oneRuleWeb{}
		c := New(Config{Workers: 1, Timeout: time.Second, RespectRobots: true}, Deps{
			Frontier: repository.NewMercator(3), Seen: repository.ExactSeen{},
			Prints: repository.NewFingerprints(), Web: web, DNS: web})
		c.Seed(u)
		c.Run(context.Background())
		if len(web.pages) != 0 {
			t.Errorf("%s: fetched a disallowed page: %v", u, web.pages)
		}
	}
}
